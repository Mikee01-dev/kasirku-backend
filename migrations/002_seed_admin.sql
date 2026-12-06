-- File: migrations/002_seed_admin.sql
-- Deskripsi: Menambahkan akun Admin default untuk testing

-- Password aslinya adalah: password123
-- Ini adalah hash Bcrypt dari password123
INSERT INTO users (name, email, password_hash, role) 
VALUES (
    'Admin KasirKu', 
    'admin@kasirku.com', 
    '$2a$12$67utZ8fG2NtXQYPia.X7TuEMXJtiEgeucXq3Ei5bmyYYaXPZVPeeW', -- Hash Bcrypt untuk "password123"
    'admin'
) ON CONFLICT (email) DO NOTHING;