package helper

import (
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type TestEmbedded struct {
	CreatedAt time.Time `db:"created_at"`
	CreatedBy *string   `db:"created_by"`
}

type TestUser struct {
	ID           string  `db:"id"`
	PhoneNumber  string  `db:"phone_number"`
	Password     string  `db:"password"`
	Name         string  `db:"name"`
	PhotoKey     *string `db:"photokey"`
	ActiveStatus bool    `db:"active_status"`
	IgnoredField string  `db:"-"`
	unexported   int
	TestEmbedded
	DeletedAt *time.Time `db:"deleted_at,omitempty"`
	DeletedBy *string    `db:"deleted_by"`
}

func TestDBColumnsAndList(t *testing.T) {
	cols := DBColumns[TestUser]()
	expectedCols := []string{
		"id", "phone_number", "password", "name", "photokey", "active_status",
		"created_at", "created_by", "deleted_at", "deleted_by",
	}

	if len(cols) != len(expectedCols) {
		t.Fatalf("panjang cols %d, diharapkan %d", len(cols), len(expectedCols))
	}

	for i, c := range expectedCols {
		if cols[i] != c {
			t.Errorf("kolom ke-%d: dapat %s, diharapkan %s", i, cols[i], c)
		}
	}

	// Test prefix
	colListPrefixed := DBColumnList[TestUser]("u")
	expectedPrefix := "u.id, u.phone_number, u.password, u.name, u.photokey, u.active_status, u.created_at, u.created_by, u.deleted_at, u.deleted_by"
	if colListPrefixed != expectedPrefix {
		t.Errorf("DBColumnList prefix mismatch:\ndapat:       %s\ndiharapkan: %s", colListPrefixed, expectedPrefix)
	}
}

func TestDBScanFields(t *testing.T) {
	var user TestUser
	ptrs, err := DBScanFields(&user)
	if err != nil {
		t.Fatalf("DBScanFields error: %v", err)
	}

	expectedLen := 10 // 10 db-tagged fields
	if len(ptrs) != expectedLen {
		t.Fatalf("panjang ptrs %d, diharapkan %d", len(ptrs), expectedLen)
	}

	// Test scanning dummy values into ptrs
	now := time.Now()
	testID := "test-uuid"
	testName := "John Doe"

	*ptrs[0].(*string) = testID
	*ptrs[3].(*string) = testName
	*ptrs[6].(*time.Time) = now

	if user.ID != testID {
		t.Errorf("user.ID mismatch: %s != %s", user.ID, testID)
	}
	if user.Name != testName {
		t.Errorf("user.Name mismatch: %s != %s", user.Name, testName)
	}
	if !user.CreatedAt.Equal(now) {
		t.Errorf("user.CreatedAt mismatch")
	}
}

func TestDBBuildInsert(t *testing.T) {
	user := TestUser{
		ID:           "id-123",
		PhoneNumber:  "08123456789",
		Password:     "secret",
		Name:         "Alice",
		ActiveStatus: true,
	}

	query, values, err := DBBuildInsert("auth.users", user, "deleted_at", "deleted_by")
	if err != nil {
		t.Fatalf("DBBuildInsert error: %v", err)
	}

	expectedQuery := "INSERT INTO auth.users (id, phone_number, password, name, photokey, active_status, created_at, created_by) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)"
	if query != expectedQuery {
		t.Errorf("DBBuildInsert query mismatch:\ndapat:       %s\ndiharapkan: %s", query, expectedQuery)
	}

	if len(values) != 8 {
		t.Fatalf("values length %d, expected 8", len(values))
	}
	if values[0] != "id-123" {
		t.Errorf("values[0] mismatch: %v", values[0])
	}
	if values[3] != "Alice" {
		t.Errorf("values[3] mismatch: %v", values[3])
	}
}

func TestDBBuildUpdate(t *testing.T) {
	user := TestUser{
		ID:           "id-123",
		PhoneNumber:  "08999999999",
		Name:         "Alice Updated",
		ActiveStatus: true,
	}

	query, values, err := DBBuildUpdate("auth.users", user, "id", "deleted_at", "deleted_by")
	if err != nil {
		t.Fatalf("DBBuildUpdate error: %v", err)
	}

	if !strings.HasPrefix(query, "UPDATE auth.users SET ") {
		t.Errorf("query tidak diawali UPDATE auth.users SET: %s", query)
	}
	if !strings.HasSuffix(query, "WHERE id = $1 AND deleted_at IS NULL") {
		t.Errorf("query tidak diakhiri WHERE id = $1 AND deleted_at IS NULL: %s", query)
	}

	// Nilai primary key harus di urutan index 0 ($1)
	if values[0] != "id-123" {
		t.Errorf("values[0] ($1 primary key) mismatch: %v", values[0])
	}
}

func TestDBBuildUpdateCOALESCE(t *testing.T) {
	user := TestUser{
		ID:   "id-123",
		Name: "Alice PATCH",
	}

	query, values, err := DBBuildUpdateCOALESCE("auth.users", user, "id", "deleted_at", "deleted_by")
	if err != nil {
		t.Fatalf("DBBuildUpdateCOALESCE error: %v", err)
	}

	if !strings.Contains(query, "name = COALESCE(NULLIF($") {
		t.Errorf("query tidak memuat COALESCE NULLIF untuk field name: %s", query)
	}
	if values[0] != "id-123" {
		t.Errorf("values[0] mismatch: %v", values[0])
	}
}

func TestPgtypeScanUUIDToString(t *testing.T) {
	m := pgtype.NewMap()
	rawUUID := []byte{0x55, 0x0e, 0x84, 0x00, 0xe2, 0x9b, 0x41, 0xd4, 0xa7, 0x16, 0x44, 0x66, 0x55, 0x44, 0x00, 0x00}

	var str string
	err := m.Scan(pgtype.UUIDOID, pgtype.BinaryFormatCode, rawUUID, &str)
	if err != nil {
		t.Fatalf("Scan binary UUID to string failed: %v", err)
	}
	expected := "550e8400-e29b-41d4-a716-446655440000"
	if str != expected {
		t.Errorf("got %s, expected %s", str, expected)
	}

	var ptrStr *string
	err = m.Scan(pgtype.UUIDOID, pgtype.BinaryFormatCode, rawUUID, &ptrStr)
	if err != nil {
		t.Fatalf("Scan binary UUID to *string failed: %v", err)
	}
	if ptrStr == nil || *ptrStr != expected {
		t.Errorf("got %v, expected %s", ptrStr, expected)
	}

	// Test nil UUID
	var nilPtrStr *string
	err = m.Scan(pgtype.UUIDOID, pgtype.BinaryFormatCode, nil, &nilPtrStr)
	if err != nil {
		t.Fatalf("Scan nil UUID to *string failed: %v", err)
	}
	if nilPtrStr != nil {
		t.Errorf("expected nil, got %v", nilPtrStr)
	}
}
