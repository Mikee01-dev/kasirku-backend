INSERT INTO users (name, email, password_hash, role) 
VALUES (
    'Admin KasirKu', 
    'admin@kasirku.com', 
    '$2a$12$67utZ8fG2NtXQYPia.X7TuEMXJtiEgeucXq3Ei5bmyYYaXPZVPeeW', -- "password123"
    'admin'
) ON CONFLICT (email) DO NOTHING;