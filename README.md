# Aincrad Boss Raid

Tugas Proyek mata kuliah Berpikir Komputasional dan Pengenalan Pemrograman (BKPP), Kelompok 19, S1 Teknologi Informasi.

Game *turn-based* sederhana di terminal yang dibuat memakai bahasa Go tanpa library tambahan (hanya `fmt`). Program ini menggunakan tipe data dasar (`string`, `int`, `float64`, `bool`), percabangan (`for-do`, `while-do`), dan perulangan (`if-else`).

## Cara Menjalankan

Jalankan lewat terminal dengan perintah:

```bash
go run main.go
```

## Isi Repository

- `main.go`: kode program utama Aincrad Boss Raid (7 lantai).
- `go.mod`: file konfigurasi modul Go agar folder proyek dikenali oleh Go.
- `flowchart/`: berisi file sumber PlantUML (`.puml`) dan hasil gambarnya (`.png`) untuk Flowchart Alur Utama dan Flowchart Sub-Alur Pertarungan & Toko Item.

## Flowchart dan Penjelasan

### 1. Flowchart Alur Utama
![Flowchart Alur Utama](flowchart/flowchart-utama.png)

### 2. Flowchart Sub-Alur Pertarungan & Toko Item
![Flowchart Sub-Alur Pertarungan dan Toko Item](flowchart/flowchart-pertarungan-toko.png)

### Penjelasan Alur Program

Program dimulai dengan mengatur status awal pemain, yaitu 100 HP, 60 MP, 25 ATK, 3 Potion, 0 koin, dan mulai dari lantai 1. Setelah itu, permainan masuk ke perulangan utama selama lantai belum lewat dari 7 dan pemain masih memilih lanjut. Di tiap lantai, program menentukan nama, HP, dan ATK bos sesuai nomor lantai, lalu masuk ke giliran pertarungan selama HP pemain dan HP bos masih di atas 0. Khusus lantai 7, status bos diubah menjadi bos terakhir Heathcliff dengan 500 HP dan 55 ATK.

Pada tiap giliran, pemain memilih aksi 1 sampai 4. Jika input salah atau syarat aksinya belum cukup, seperti MP kurang, Potion habis, atau HP sudah penuh, program mencetak pesan error dan bos tidak menyerang balik. Jika aksinya sah, efek serangan atau pemulihan dijalankan, lalu bos membalas selama masih hidup dengan serangan terpotong setengah saat pemain bertahan. Begitu bos kalah, pemain mendapat koin hadiah dan bonus berdasarkan persentase sisa HP. Khusus setelah lantai 3 dan lantai 6, pemain naik level dengan HP dan MP penuh lalu masuk ke Toko Item untuk membeli Potion atau menambah ATK. Sebelum naik lantai, program menanyakan apakah pemain ingin lanjut atau berhenti sampai permainan berakhir karena kalah, keluar, atau menyelesaikan lantai 7.

## Pseudocode

```text
Program AincradBossRaid
kamus
    bos, aksi, shop, lanjut: string
    hp, maxHP, atk, hpBos, atkBos, dmg, dmgBos, persenHP: real
    mp, maxMP, potion, koin, lantai, giliran, hadiah, bonus: integer
    bertahan, valid: boolean
algoritma
    maxHP = 100
    hp = maxHP
    maxMP = 60
    mp = maxMP
    atk = 25
    potion = 3
    koin = 0
    lantai = 1
    lanjut = "y"

    output("Aincrad Boss Raid")

    while lantai <= 7 and (lanjut == "y" or lanjut == "Y") do
        if lantai == 1 then
            bos = "Frenzy Boar"
        else if lantai == 2 then
            bos = "Illfang the Kobold Lord"
        else if lantai == 3 then
            bos = "Baran General Taurus"
        else if lantai == 4 then
            bos = "The Fatal Scythe"
        else if lantai == 5 then
            bos = "The Gleam Eyes"
        else if lantai == 6 then
            bos = "The Skull Reaper"
        else if lantai == 7 then
            bos = "Heathcliff"
        endif

        hpBos = 40 + (lantai * 40)
        atkBos = lantai * 5
        if lantai == 7 then
            hpBos = 500
            atkBos = 55
        endif

        bertahan = false
        giliran = 1

        output("Lantai ", lantai, " - ", bos)

        while hp > 0 and hpBos > 0 do
            valid = false
            output("Giliran ", giliran)
            output("HP: ", hp, " / ", maxHP)
            output("MP: ", mp, " / ", maxMP)
            output("Potion: ", potion, " / 5")
            output("HP Bos: ", hpBos, " ATK Bos: ", atkBos)
            output("1. Serang")
            output("2. Skill (20 MP)")
            output("3. Potion (+50 HP)")
            output("4. Bertahan (+10 MP)")
            output("Pilih aksi (1-4): ")
            input(aksi)

            if aksi == "1" then
                if giliran % 3 == 0 then
                    dmg = atk * 1.5
                    output("Critical! Damage: ", dmg)
                else
                    dmg = atk
                    output("Serang biasa. Damage: ", dmg)
                endif
                hpBos = hpBos - dmg
                valid = true
            else if aksi == "2" then
                if mp >= 20 then
                    mp = mp - 20
                    dmg = atk * 2
                    hpBos = hpBos - dmg
                    output("Skill digunakan! Damage: ", dmg)
                    valid = true
                else
                    output("MP tidak cukup")
                endif
            else if aksi == "3" then
                if potion <= 0 then
                    output("Potion habis")
                else if hp >= maxHP then
                    output("HP sudah penuh")
                else
                    hp = hp + 50
                    if hp > maxHP then
                        hp = maxHP
                    endif
                    potion = potion - 1
                    output("HP pulih +50. Sisa potion: ", potion)
                    valid = true
                endif
            else if aksi == "4" then
                bertahan = true
                mp = mp + 10
                if mp > maxMP then
                    mp = maxMP
                endif
                output("Bertahan aktif, MP +10")
                valid = true
            else
                output("Input salah, pilih 1-4")
            endif

            if valid == true then
                if hpBos > 0 then
                    if bertahan == true then
                        dmgBos = atkBos * 0.5
                        bertahan = false
                    else
                        dmgBos = atkBos
                    endif
                    hp = hp - dmgBos
                    output(bos, " menyerang sebesar ", dmgBos)
                endif
                giliran = giliran + 1
            endif
        endwhile

        if hp <= 0 then
            output("Game Over")
            lanjut = "n"
        else
            output(bos, " kalah!")

            hadiah = lantai * 20
            persenHP = (hp * 100) / maxHP

            if persenHP == 100 then
                bonus = 50
            else if persenHP >= 50 then
                bonus = 20
            else
                bonus = 0
            endif

            koin = koin + hadiah + bonus
            output("Sisa HP: ", persenHP, " %")
            output("Dapat koin: ", hadiah, " + bonus: ", bonus)
            output("Total koin: ", koin)

            if lantai % 3 == 0 and lantai < 7 then
                maxHP = maxHP * 2
                maxMP = maxMP + 20
                atk = atk + 10
                hp = maxHP
                mp = maxMP

                output("Level up! HP dan MP penuh")
                output("Max HP: ", maxHP, " Max MP: ", maxMP, " ATK: ", atk)

                shop = ""
                while shop != "3" do
                    output("Toko Item")
                    output("Koin: ", koin, " ATK: ", atk, " Potion: ", potion, " / 5")
                    output("1. Beli Potion (30 koin)")
                    output("2. Upgrade ATK +10 (50 koin)")
                    output("3. Keluar")
                    output("Pilih (1-3): ")
                    input(shop)

                    if shop == "1" then
                        if potion >= 5 then
                            output("Potion sudah penuh")
                        else if koin >= 30 then
                            koin = koin - 30
                            potion = potion + 1
                            output("Berhasil beli potion. Total: ", potion)
                        else
                            output("Koin kurang")
                        endif
                    else if shop == "2" then
                        if koin >= 50 then
                            koin = koin - 50
                            atk = atk + 10
                            output("ATK naik jadi ", atk)
                        else
                            output("Koin kurang")
                        endif
                    else if shop != "3" then
                        output("Pilihan salah, pilih 1-3")
                    endif
                endwhile
            endif

            if lantai < 7 then
                output("Lanjut lantai berikutnya? (y/n): ")
                input(lanjut)
                while lanjut != "y" and lanjut != "Y" and lanjut != "n" and lanjut != "N" do
                    output("Input salah, ketik y atau n: ")
                    input(lanjut)
                endwhile
            endif

            lantai = lantai + 1
        endif
    endwhile

    if lantai > 7 and hp > 0 then
        output("Menang! Semua lantai selesai.")
    else if hp > 0 then
        output("Keluar dari game.")
    endif
endprogram
```
