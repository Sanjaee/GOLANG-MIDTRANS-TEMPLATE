# Menghapus Secret dari History agar Push ke GitHub Berhasil

Secret (Midtrans key) masih ada di **commit lama** `053c0d34`. Push akan tetap ditolak sampai history diperbaiki.

## Cara 1: Rebase & amend (hapus secret dari commit lama)

Jalankan di PowerShell dari folder project (`go-snap`):

```powershell
# 1. Pastikan .env tidak ikut ter-commit
git rm --cached .env 2>$null

# 2. Lihat hash commit yang bermasalah dan parent-nya
git log --oneline -5

# 3. Jika 053c0d34 adalah commit TERAKHIR:
git add -A
git commit --amend --no-edit
git push --force-with-lease

# 4. Jika 053c0d34 BUKAN commit terakhir (ada commit di atasnya):
#    Ganti COMMIT_ID dengan hash commit di atas 053c0d34 (misalnya HEAD)
git rebase -i 053c0d34^

#    Di editor: ubah "pick" menjadi "edit" untuk baris 053c0d34, simpan.
#    Lalu jalankan:
git add be/internal/config/config.go
git rm --cached .env 2>$null
git commit --amend --no-edit
git rebase --continue
git push --force-with-lease
```

## Cara 2: Reset dan buat ulang 1 commit (paling sederhana)

**Perhatian:** Ini mengganti semua commit di branch dengan satu commit baru.

```powershell
# 1. Hash parent dari commit bermasalah (satu langkah sebelum 053c0d34)
$parent = git rev-parse 053c0d34^

# 2. Reset soft ke sana (semua perubahan tetap, tapi jadi unstaged)
git reset --soft $parent

# 3. Pastikan .env tidak ikut
git reset HEAD .env 2>$null
git rm --cached .env 2>$null

# 4. Stage semua KECUALI .env ( .gitignore sudah mengabaikan .env )
git add .
git status
# Pastikan .env tidak ada di "Changes to be committed"

# 5. Commit ulang
git commit -m "chore: remove secrets, use env only"

# 6. Push (force karena history berubah)
git push --force-with-lease
```

## Setelah berhasil

- Key Midtrans hanya di **.env** (lokal) dan di **environment** server.
- Jangan commit file **.env**.
- Untuk deploy: set env `MIDTRANS_SERVER_KEY` dan `MIDTRANS_CLIENT_KEY` di hosting (Vercel, Railway, Docker, dll).
