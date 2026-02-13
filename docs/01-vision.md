# Axis Vision

## Product statement
Axis ditujukan untuk developer **pemula dan profesional** yang ingin membangun RESTful API di Go dengan pengalaman pengembangan yang terasa seperti Django: terstruktur, opiniated, dan produktif.

## Problem yang diselesaikan
Banyak pemula Go kesulitan memulai karena terlalu banyak pilihan arsitektur. Axis memberi baseline jelas agar:
- onboarding lebih cepat,
- pola kode konsisten,
- siap tumbuh untuk kebutuhan produksi.

## Target user
1. **Pemula**
   - Baru belajar backend Go.
   - Butuh struktur jelas tanpa terlalu banyak keputusan teknis di awal.
2. **Profesional**
   - Sudah berpengalaman dan ingin boilerplate API yang ringkas namun rapi.
   - Ingin baseline yang mudah dikembangkan menjadi production-grade.

## Scope v1
- RESTful API murni (tanpa rendering template HTML).
- Routing, middleware dasar, format response standar.
- Health check, error handling, logging awal.
- Fondasi testing dan integrasi database.

## Non-goals (v1)
- Bukan full-stack MVC seperti Django lengkap.
- Tidak memprioritaskan admin panel otomatis.
- Tidak fokus ke GraphQL atau gRPC terlebih dahulu.

## Prinsip arsitektur
- API-first.
- Konvensi lebih diutamakan dari konfigurasi.
- Kode mudah dibaca dan mudah dipelajari.
- Siap evolusi ke production (observability, security, CI/CD).