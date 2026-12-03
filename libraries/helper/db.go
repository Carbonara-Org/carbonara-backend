package helper

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
)

const DBTag = "db"

// fieldInfo menyimpan metadata satu kolom dari struct field.
type fieldInfo struct {
	ColumnName string
	Index      []int
	Type       reflect.Type
}

// structMeta menyimpan metadata semua kolom database dari sebuah struct.
type structMeta struct {
	Columns      []string
	Fields       []fieldInfo
	ColumnToInfo map[string]fieldInfo
}

var metaCache sync.Map // map[reflect.Type]*structMeta

// getStructMeta mengembalikan metadata struct dari cache atau membuatnya lewat refleksi.
func getStructMeta(t reflect.Type) (*structMeta, error) {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil, errors.New("helper/db: target harus berupa struct atau pointer ke struct")
	}

	if cached, ok := metaCache.Load(t); ok {
		return cached.(*structMeta), nil
	}

	meta := &structMeta{
		Columns:      make([]string, 0),
		Fields:       make([]fieldInfo, 0),
		ColumnToInfo: make(map[string]fieldInfo),
	}

	extractStructFields(t, nil, meta)

	metaCache.Store(t, meta)
	return meta, nil
}

func extractStructFields(t reflect.Type, indexPrefix []int, meta *structMeta) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Lewati unexported fields
		if !field.IsExported() {
			continue
		}

		currentIndex := append(indexPrefix, i)

		// Tangani embedded anonymous struct (jika tidak ada db tag)
		if field.Anonymous {
			fieldType := field.Type
			if fieldType.Kind() == reflect.Ptr {
				fieldType = fieldType.Elem()
			}
			if fieldType.Kind() == reflect.Struct && field.Tag.Get(DBTag) == "" {
				extractStructFields(fieldType, currentIndex, meta)
				continue
			}
		}

		tag := field.Tag.Get(DBTag)
		if tag == "" || tag == "-" {
			continue
		}

		// Ambil nama kolom sebelum tanda koma (misal `db:"created_at,omitempty"`)
		colName := tag
		if idx := strings.Index(tag, ","); idx != -1 {
			colName = tag[:idx]
		}
		colName = strings.TrimSpace(colName)
		if colName == "" || colName == "-" {
			continue
		}

		fInfo := fieldInfo{
			ColumnName: colName,
			Index:      currentIndex,
			Type:       field.Type,
		}

		meta.Columns = append(meta.Columns, colName)
		meta.Fields = append(meta.Fields, fInfo)
		meta.ColumnToInfo[colName] = fInfo
	}
}

// DBColumns mengembalikan daftar nama kolom dari struct T berdasarkan tag `db`.
// Jika prefix diberikan (misal "u"), setiap nama kolom diawali dengan prefix (misal "u.id").
func DBColumns[T any](prefix ...string) []string {
	var zero T
	meta, err := getStructMeta(reflect.TypeOf(zero))
	if err != nil {
		return nil
	}

	p := ""
	if len(prefix) > 0 && prefix[0] != "" {
		p = prefix[0] + "."
	}

	if p == "" {
		cols := make([]string, len(meta.Columns))
		copy(cols, meta.Columns)
		return cols
	}

	cols := make([]string, len(meta.Columns))
	for i, c := range meta.Columns {
		cols[i] = p + c
	}
	return cols
}

// DBColumnList mengembalikan string daftar kolom yang digabung dengan tanda koma.
// Contoh: DBColumnList[domain.Users]("u") -> "u.id, u.phone_number, u.name, ..."
func DBColumnList[T any](prefix ...string) string {
	cols := DBColumns[T](prefix...)
	return strings.Join(cols, ", ")
}

// DBScanFields menerima pointer ke struct dan mengembalikan slice of pointers ([]any)
// yang memetakan masing-masing field struct sesuai urutan kolom pada DBColumns.
// Slice ini dapat langsung dipassing ke row.Scan(...) atau rows.Scan(...).
func DBScanFields(dest any, excludeCols ...string) ([]any, error) {
	val := reflect.ValueOf(dest)
	if val.Kind() != reflect.Ptr || val.IsNil() {
		return nil, errors.New("helper/db: dest harus berupa pointer ke struct yang valid")
	}

	elem := val.Elem()
	if elem.Kind() != reflect.Struct {
		return nil, errors.New("helper/db: dest harus menunjuk ke struct")
	}

	meta, err := getStructMeta(elem.Type())
	if err != nil {
		return nil, err
	}

	excludeMap := make(map[string]bool, len(excludeCols))
	for _, c := range excludeCols {
		excludeMap[c] = true
	}

	ptrs := make([]any, 0, len(meta.Fields))
	for _, f := range meta.Fields {
		if excludeMap[f.ColumnName] {
			continue
		}

		fieldVal := elem.FieldByIndex(f.Index)
		if !fieldVal.CanAddr() {
			return nil, fmt.Errorf("helper/db: field %s tidak dapat di-address", f.ColumnName)
		}
		ptrs = append(ptrs, fieldVal.Addr().Interface())
	}

	return ptrs, nil
}

// DBInsertParts mengekstrak daftar kolom, placeholders ($1, $2, ...), dan slice nilai
// dari struct entity untuk kebutuhan kueri INSERT.
func DBInsertParts(entity any, excludeCols ...string) (cols []string, placeholders []string, values []any, err error) {
	val := reflect.ValueOf(entity)
	for val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return nil, nil, nil, errors.New("helper/db: entity bernilai nil")
		}
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return nil, nil, nil, errors.New("helper/db: entity harus berupa struct")
	}

	meta, err := getStructMeta(val.Type())
	if err != nil {
		return nil, nil, nil, err
	}

	excludeMap := make(map[string]bool, len(excludeCols))
	for _, c := range excludeCols {
		excludeMap[c] = true
	}

	paramIdx := 1
	for _, f := range meta.Fields {
		if excludeMap[f.ColumnName] {
			continue
		}

		fieldVal := val.FieldByIndex(f.Index)
		cols = append(cols, f.ColumnName)
		placeholders = append(placeholders, fmt.Sprintf("$%d", paramIdx))
		values = append(values, fieldVal.Interface())
		paramIdx++
	}

	return cols, placeholders, values, nil
}

// DBBuildInsert membuat kueri INSERT lengkap beserta slice argumennya dari struct entity.
// Contoh: DBBuildInsert("auth.users", user, "deleted_at", "deleted_by")
// Hasil query: "INSERT INTO auth.users (id, name, ...) VALUES ($1, $2, ...)"
func DBBuildInsert(tableName string, entity any, excludeCols ...string) (query string, values []any, err error) {
	cols, placeholders, vals, err := DBInsertParts(entity, excludeCols...)
	if err != nil {
		return "", nil, err
	}

	q := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		tableName,
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)
	return q, vals, nil
}

// DBBuildUpdate menyusun kueri UPDATE untuk semua kolom (selain primaryKeyCol dan excludeCols).
// Menggunakan parameterized query: SET col1 = $2, col2 = $3 ... WHERE pk = $1 AND deleted_at IS NULL
func DBBuildUpdate(tableName string, entity any, primaryKeyCol string, excludeCols ...string) (query string, values []any, err error) {
	val := reflect.ValueOf(entity)
	for val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return "", nil, errors.New("helper/db: entity bernilai nil")
		}
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return "", nil, errors.New("helper/db: entity harus berupa struct")
	}

	meta, err := getStructMeta(val.Type())
	if err != nil {
		return "", nil, err
	}

	excludeMap := make(map[string]bool, len(excludeCols)+1)
	excludeMap[primaryKeyCol] = true
	for _, c := range excludeCols {
		excludeMap[c] = true
	}

	// Ambil nilai primary key terlebih dahulu untuk $1
	pkInfo, ok := meta.ColumnToInfo[primaryKeyCol]
	if !ok {
		return "", nil, fmt.Errorf("helper/db: primary key %s tidak ditemukan pada struct", primaryKeyCol)
	}
	pkValue := val.FieldByIndex(pkInfo.Index).Interface()
	values = append(values, pkValue)

	setClauses := make([]string, 0, len(meta.Fields))
	paramIdx := 2

	for _, f := range meta.Fields {
		if excludeMap[f.ColumnName] {
			continue
		}

		fieldVal := val.FieldByIndex(f.Index)
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", f.ColumnName, paramIdx))
		values = append(values, fieldVal.Interface())
		paramIdx++
	}

	q := fmt.Sprintf("UPDATE %s SET %s WHERE %s = $1 AND deleted_at IS NULL",
		tableName,
		strings.Join(setClauses, ", "),
		primaryKeyCol,
	)
	return q, values, nil
}

// DBBuildUpdateCOALESCE menyusun kueri UPDATE dengan COALESCE($n, col_name)
// untuk mendukung Partial Update (PATCH) di mana nilai nil atau nol tidak menimpa database.
func DBBuildUpdateCOALESCE(tableName string, entity any, primaryKeyCol string, excludeCols ...string) (query string, values []any, err error) {
	val := reflect.ValueOf(entity)
	for val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return "", nil, errors.New("helper/db: entity bernilai nil")
		}
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return "", nil, errors.New("helper/db: entity harus berupa struct")
	}

	meta, err := getStructMeta(val.Type())
	if err != nil {
		return "", nil, err
	}

	excludeMap := make(map[string]bool, len(excludeCols)+1)
	excludeMap[primaryKeyCol] = true
	for _, c := range excludeCols {
		excludeMap[c] = true
	}

	pkInfo, ok := meta.ColumnToInfo[primaryKeyCol]
	if !ok {
		return "", nil, fmt.Errorf("helper/db: primary key %s tidak ditemukan pada struct", primaryKeyCol)
	}
	pkValue := val.FieldByIndex(pkInfo.Index).Interface()
	values = append(values, pkValue)

	setClauses := make([]string, 0, len(meta.Fields))
	paramIdx := 2

	for _, f := range meta.Fields {
		if excludeMap[f.ColumnName] {
			continue
		}

		fieldVal := val.FieldByIndex(f.Index)
		if f.Type.Kind() == reflect.String {
			setClauses = append(setClauses, fmt.Sprintf("%s = COALESCE(NULLIF($%d, ''), %s)", f.ColumnName, paramIdx, f.ColumnName))
		} else {
			setClauses = append(setClauses, fmt.Sprintf("%s = COALESCE($%d, %s)", f.ColumnName, paramIdx, f.ColumnName))
		}
		values = append(values, fieldVal.Interface())
		paramIdx++
	}

	q := fmt.Sprintf("UPDATE %s SET %s WHERE %s = $1 AND deleted_at IS NULL",
		tableName,
		strings.Join(setClauses, ", "),
		primaryKeyCol,
	)
	return q, values, nil
}

// DBCollectOne mengumpulkan satu baris data hasil query ke pointer struct T
// menggunakan pemetaan kolom pgx berbasis nama (tag `db` didukung pgx v5).
// Otomatis menutup rows setelah selesai.
func DBCollectOne[T any](rows pgx.Rows) (*T, error) {
	return pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByNameLax[T])
}

// DBCollectAll mengumpulkan seluruh baris data hasil query ke slice struct T
// menggunakan pemetaan kolom pgx berbasis nama (tag `db` didukung pgx v5).
// Otomatis menutup rows setelah selesai.
func DBCollectAll[T any](rows pgx.Rows) ([]T, error) {
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[T])
}
