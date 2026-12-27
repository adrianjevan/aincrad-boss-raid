package main

import "fmt"

func main() {
	var bos, aksi, shop, lanjut string
	var hp, maxHP, atk, hpBos, atkBos, dmg, dmgBos, persenHP float64
	var mp, maxMP, potion, koin, lantai, giliran, hadiah, bonus int
	var bertahan, valid bool

	maxHP = 100
	hp = maxHP
	maxMP = 60
	mp = maxMP
	atk = 25
	potion = 3
	koin = 0
	lantai = 1
	lanjut = "y"

	fmt.Println("Aincrad Boss Raid")

	for lantai <= 7 && (lanjut == "y" || lanjut == "Y") {
		if lantai == 1 {
			bos = "Frenzy Boar"
		} else if lantai == 2 {
			bos = "Illfang the Kobold Lord"
		} else if lantai == 3 {
			bos = "Baran General Taurus"
		} else if lantai == 4 {
			bos = "The Fatal Scythe"
		} else if lantai == 5 {
			bos = "The Gleam Eyes"
		} else if lantai == 6 {
			bos = "The Skull Reaper"
		} else if lantai == 7 {
			bos = "Heathcliff"
		}

		hpBos = 40 + float64(lantai*40)
		atkBos = float64(lantai * 5)
		if lantai == 7 {
			hpBos = 500
			atkBos = 55
		}

		bertahan = false
		giliran = 1

		fmt.Println()
		fmt.Println("Lantai", lantai, "-", bos)

		for hp > 0 && hpBos > 0 {
			valid = false
			fmt.Println()
			fmt.Println("Giliran", giliran)
			fmt.Println("HP:", hp, "/", maxHP)
			fmt.Println("MP:", mp, "/", maxMP)
			fmt.Println("Potion:", potion, "/ 5")
			fmt.Println("HP Bos:", hpBos, "ATK Bos:", atkBos)
			fmt.Println("1. Serang")
			fmt.Println("2. Skill (20 MP)")
			fmt.Println("3. Potion (+50 HP)")
			fmt.Println("4. Bertahan (+10 MP)")
			fmt.Print("Pilih aksi (1-4): ")
			fmt.Scan(&aksi)

			if aksi == "1" {
				if giliran%3 == 0 {
					dmg = atk * 1.5
					fmt.Println("Critical! Damage:", dmg)
				} else {
					dmg = atk
					fmt.Println("Serang biasa. Damage:", dmg)
				}
				hpBos = hpBos - dmg
				valid = true
			} else if aksi == "2" {
				if mp >= 20 {
					mp = mp - 20
					dmg = atk * 2
					hpBos = hpBos - dmg
					fmt.Println("Skill digunakan! Damage:", dmg)
					valid = true
				} else {
					fmt.Println("MP tidak cukup")
				}
			} else if aksi == "3" {
				if potion <= 0 {
					fmt.Println("Potion habis")
				} else if hp >= maxHP {
					fmt.Println("HP sudah penuh")
				} else {
					hp = hp + 50
					if hp > maxHP {
						hp = maxHP
					}
					potion = potion - 1
					fmt.Println("HP pulih +50. Sisa potion:", potion)
					valid = true
				}
			} else if aksi == "4" {
				bertahan = true
				mp = mp + 10
				if mp > maxMP {
					mp = maxMP
				}
				fmt.Println("Bertahan aktif, MP +10")
				valid = true
			} else {
				fmt.Println("Input salah, pilih 1-4")
			}

			if valid == true {
				if hpBos > 0 {
					if bertahan == true {
						dmgBos = atkBos * 0.5
						bertahan = false
					} else {
						dmgBos = atkBos
					}
					hp = hp - dmgBos
					fmt.Println(bos, "menyerang sebesar", dmgBos)
				}
				giliran = giliran + 1
			}
		}

		if hp <= 0 {
			fmt.Println()
			fmt.Println("Game Over")
			lanjut = "n"
		} else {
			fmt.Println()
			fmt.Println(bos, "kalah!")

			hadiah = lantai * 20
			persenHP = (hp * 100) / maxHP

			if persenHP == 100 {
				bonus = 50
			} else if persenHP >= 50 {
				bonus = 20
			} else {
				bonus = 0
			}

			koin = koin + hadiah + bonus
			fmt.Println("Sisa HP:", persenHP, "%")
			fmt.Println("Dapat koin:", hadiah, "+ bonus:", bonus)
			fmt.Println("Total koin:", koin)

			if lantai%3 == 0 && lantai < 7 {
				maxHP = maxHP * 2
				maxMP = maxMP + 20
				atk = atk + 10
				hp = maxHP
				mp = maxMP

				fmt.Println()
				fmt.Println("Level up! HP dan MP penuh")
				fmt.Println("Max HP:", maxHP, "Max MP:", maxMP, "ATK:", atk)

				shop = ""
				for shop != "3" {
					fmt.Println()
					fmt.Println("Toko Item")
					fmt.Println("Koin:", koin, "ATK:", atk, "Potion:", potion, "/ 5")
					fmt.Println("1. Beli Potion (30 koin)")
					fmt.Println("2. Upgrade ATK +10 (50 koin)")
					fmt.Println("3. Keluar")
					fmt.Print("Pilih (1-3): ")
					fmt.Scan(&shop)

					if shop == "1" {
						if potion >= 5 {
							fmt.Println("Potion sudah penuh")
						} else if koin >= 30 {
							koin = koin - 30
							potion = potion + 1
							fmt.Println("Berhasil beli potion. Total:", potion)
						} else {
							fmt.Println("Koin kurang")
						}
					} else if shop == "2" {
						if koin >= 50 {
							koin = koin - 50
							atk = atk + 10
							fmt.Println("ATK naik jadi", atk)
						} else {
							fmt.Println("Koin kurang")
						}
					} else if shop != "3" {
						fmt.Println("Pilihan salah, pilih 1-3")
					}
				}
			}

			if lantai < 7 {
				fmt.Println()
				fmt.Print("Lanjut lantai berikutnya? (y/n): ")
				fmt.Scan(&lanjut)
				for lanjut != "y" && lanjut != "Y" && lanjut != "n" && lanjut != "N" {
					fmt.Print("Input salah, ketik y atau n: ")
					fmt.Scan(&lanjut)
				}
			}

			lantai = lantai + 1
		}
	}

	if lantai > 7 && hp > 0 {
		fmt.Println()
		fmt.Println("Menang! Semua lantai selesai.")
	} else if hp > 0 {
		fmt.Println()
		fmt.Println("Keluar dari game.")
	}
}
