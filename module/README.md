# Feature Modules (`module/`)

Direktori ini menyimpan seluruh modul domain aplikasi dengan arsitektur **Modular Monolith + Clean Architecture**.

## Konvensi Struktur Setiap Modul

Saat konteks bisnis dan fitur mulai didefinisikan, buat satu subdirektori per fitur dengan struktur 4 layer standar:

```text
module/<feature-name>/
├── domain/
│   ├── entity.go          # Entitas domain
│   ├── request.go         # DTO request + tag validasi (`validate:"..."`)
│   ├── response.go        # DTO response + tag Swagger (`example:"..."`)
│   ├── repository.go      # Kontrak interface Repository
│   └── usecase.go         # Kontrak interface Usecase
├── repository/
│   └── postgresql/        # Implementasi SQL menggunakan pgxpool + transaction.DBTX
├── usecase/               # Orkestrasi logika aplikasi
├── delivery/
│   └── http/              # Handler Fiber v3 + anotasi Swagger
└── module.go              # Deklarasi fx.Module (Provide + Invoke route registration)
```

Setelah modul dibuat, daftarkan `<feature>module.Module` di `cmd/serve.go`.
