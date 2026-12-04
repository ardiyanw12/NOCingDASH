# NOCingDASH — Product Goals

## 1. Product Vision

Membangun platform Network Operations Center (NOC) terintegrasi untuk ISP yang mampu mengelola seluruh operasional jaringan, pelanggan, MikroTik, dan perangkat pelanggan melalui satu dashboard terpusat.

## 2. Primary Goals

- Centralized network management.
- Centralized customer management.
- Multi-tenant dan multi-site management.
- Otomatisasi konfigurasi dan provisioning.
- Sinkronisasi bidirectional antara database dan MikroTik.
- Remote management melalui jaringan VPN.
- Native TR-069 ACS untuk pengelolaan perangkat pelanggan.
- Realtime monitoring dan notifikasi.
- Mengurangi pekerjaan manual administrator dan teknisi.
- Mendukung self-hosted dan SaaS.

## 3. Engineering Goals

- Framework-first dan library-first.
- Meminimalkan implementasi custom yang tidak diperlukan.
- Efisiensi CPU, RAM, storage, dan network.
- Modular, maintainable, scalable, dan extensible.
- Menghindari overengineering.
- Memastikan isolasi antar-tenant.
- Mempercepat pengembangan tanpa mengurangi kualitas.

## 4. Capacity Goals

Target minimum yang harus divalidasi:

- 10.000 pelanggan.
- 10.000 perangkat ACS.
- 100 MikroTik.
- 50 concurrent users.
- 4 vCPU.
- 8 GB RAM.

## 5. User Experience Goals

- UniFi-inspired dashboard.
- Modern, minimal, konsisten, dan responsif.
- Mudah digunakan administrator dan teknisi.
- Informasi jaringan mudah dipahami.
- Meminimalkan jumlah langkah untuk menyelesaikan pekerjaan.
- Bahasa Indonesia dan English.

## 6. Definition of Success

NOCingDASH dinyatakan berhasil apabila seluruh requirement MVP berfungsi pada lingkungan nyata, seluruh acceptance criteria terpenuhi, target kapasitas terbukti melalui pengujian, dan sistem dapat digunakan untuk operasional ISP sehari-hari.

Keberhasilan tidak diukur berdasarkan jumlah kode, jumlah file, atau jumlah halaman UI, tetapi berdasarkan fungsi yang benar-benar berjalan, stabilitas, keamanan, performa, dan manfaat operasional.
