# KasirKu — Point of Sales dan Inventory Management API

## Deskripsi Sistem
KasirKu adalah backend REST API untuk kasir dan manajemen stok UMKM. Sistem ini menerapkan keamanan (JWT dan role-based access), integritas data transaksi (database transaction dan row-level locking), serta dokumentasi API (Swagger). Tujuannya meminimalkan salah catat stok dan mencegah stok minus saat banyak transaksi masuk bersamaan.

## Role pada Sistem
| Role | Hak Akses Utama |
| :--- | :--- |
| **Admin** | Mengelola user dan data produk, melihat laporan penjualan |
| **Kasir** | Melihat produk, membuat transaksi (checkout), melihat riwayat |

## Fitur dan Modul Kuliah
| Fitur | Deskripsi Teknis | Modul |
| :--- | :--- | :--- |
| Authentication dan Authorization | Login JWT, password di-hash Bcrypt, role Admin dan Kasir | 5 dan 7 |
| Product Management (CRUD) | Produk, kategori, harga, stok, dengan validasi input | 3 dan 7 |
| Transactions (Checkout) | Checkout multi-item memakai database transaction dan SELECT ... FOR UPDATE | 9 |
| Reporting dan Pagination | Laporan penjualan dengan filter, sort, dan keyset pagination | 3 dan 7 |
| Standardized Error Handling | Response error JSON seragam, tidak membocorkan error database | 7 |
| API Documentation | Dokumentasi interaktif Swagger (OpenAPI) | 12 |

## Rancangan Database (PostgreSQL)
*   **users**: id, name, email, password_hash, role, created_at.
*   **products**: id, sku, name, category, price, stock, is_active, created_at, updated_at.
*   **transactions**: id, user_id, total_amount, payment_method, status, created_at.
*   **transaction_items**: id, transaction_id, product_id, quantity, subtotal.
*   **refresh_tokens**: id, user_id, token_hash, expires_at.

## Struktur Folder
```text
kasirku-backend/
|-- app/
|   |-- model/
|   |-- repository/
|   `-- service/
|-- route/
|-- middleware/
|-- helper/
|-- config/
|-- database/
|-- migrations/
|-- docs/
|-- main.go
|-- .env.example
|-- README.md
```

## Ringkasan Pembagian Tugas (Fase 1)
| Orang | Nama | Branch | File Utama |
| :--- | :--- | :--- | :--- |
| **A (Git Master)** | **Michael** | `main`, `feat/service-product`, `feat/wiring` | `product_service.go`, `main.go`, `README.md` |
| **B** | **Rafael** | `feat/migration`, `feat/database-pkg`, `feat/repository-product` | `001_init.sql`, `postgres.go`, `product_repository.go` |
| **C** | **Sovia** | `feat/model`, `feat/route-product`, `feat/config` | `product.go`, `product_route.go`, `config.go` |

---

## Rancangan Fase 2 (Pengembangan)
Setelah Fase 1 (Boilerplate CRUD Product) berhasil diimplementasikan dan di-*merge*, proyek akan dilanjutkan ke Fase 2 untuk memenuhi standar *Enterprise Application*.

### 1. Fitur Lanjutan & Alur Bisnis
| Fitur | Deskripsi Teknis | Penanggung Jawab |
| :--- | :--- | :--- |
| **Authentication & Authorization** | Implementasi JWT (Access & Refresh Token). Password di-hash dengan Bcrypt. Middleware untuk validasi token dan Role-Based Access Control (RBAC). | C (Rafael) |
| **Transactions (Checkout)** | Proses checkout multi-item yang aman menggunakan **Database Transaction** dan **Row-Level Locking** (`SELECT FOR UPDATE`) untuk mencegah *race condition* stok minus. | A (Michael) |
| **Reporting & Pagination** | Laporan penjualan dengan *keyset pagination* untuk performa optimal pada data besar. | B (Sovia) |
| **Standardized Error Handling** | Memusatkan seluruh *error handling* di satu tempat dengan format JSON seragam (menyembunyikan detail error database dari client). | C (Rafael) |
| **API Documentation (Swagger)** | Menambahkan anotasi Swagger pada route dan menyajikan Swagger UI. | C (Rafael) |

### 2. Alur Bisnis Kritis: Checkout (Transaction & Locking)
Saat endpoint `POST /api/v1/transactions` dipanggil oleh Kasir, service akan menjalankan urutan berikut:
1.  **`BEGIN`** Database Transaction.
2.  Kunci baris produk yang dibeli dengan query **`SELECT ... FOR UPDATE`**. (Mencegah kasir lain mengubah stok di saat bersamaan).
3.  Cek ketersediaan stok. Jika stok kurang, lakukan **`ROLLBACK`** dan kembalikan error `400 Bad Request` (`ErrInsufficientStock`).
4.  Kurangi stok: **`UPDATE products SET stock = stock - qty`**.
5.  Catat data ke tabel `transactions` dan `transaction_items`.
6.  **`COMMIT`** transaksi.

Dengan alur ini, 100 request checkout di detik yang sama tidak akan membuat stok menjadi minus.

### 3. Ringkasan Branch Fase 2
| Orang | Branch Fase 2 | File Utama |
| :--- | :--- | :--- |
| **A (Michael)** | `feat/service-transaction` | `transaction_service.go`, `transaction_route.go`, `main.go` |
| **B (Sovia)** | `feat/repository-transaction`, `feat/transaction-manager` | `transaction_repository.go`, `database/tx_manager.go` |
| **C (Rafael)** | `feat/auth-middleware`, `feat/swagger-route` | `middleware/auth.go`, `docs/swagger.json` |

## Cara Menjalankan Proyek
1. Clone repo: `git clone https://github.com/Mikee01-dev/kasirku-backend.git`
2. Masuk folder: `cd kasirku-backend`
3. Copy env: `cp .env.example .env`
4. Sesuaikan isi `.env` dengan database lokal.
5. Jalankan migrasi: `psql -U postgres -d kasirku_db -f migrations/001_init.sql`
6. Jalankan: `go run main.go`
