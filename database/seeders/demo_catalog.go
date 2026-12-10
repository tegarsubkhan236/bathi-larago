package seeders

import "app/models"

type demoBranch struct {
	code, name, cashier, email string
}

type demoDivision struct {
	code, name, kind, prefix string
	branches                 [3]demoBranch
	suppliers                [2]demoSupplier
	products                 [10]demoProduct
}

type demoSupplier struct {
	name, city string
}

type demoProduct struct {
	code, name, category, variant string
	price, cost                   int64
	recipe                        []demoIngredient
}

type demoIngredient struct {
	name, unit, quantity string
	cost                 int64
}

var demoDivisions = []demoDivision{
	{
		code: "FNB", name: "F&B", kind: models.FoodBeverage, prefix: "FNB",
		branches: [3]demoBranch{
			{"DGO", "Kedai Nusa Dago", "Nadia Ramadhani", "cashier@bathi.test"},
			{"BRG", "Kedai Nusa Braga", "Dimas Ardiansyah", "kasir.braga@bathi.test"},
			{"GGR", "Kedai Nusa Gegerkalong", "Rani Permata", "kasir.gegerkalong@bathi.test"},
		},
		suppliers: [2]demoSupplier{{"CV Rancabali Roastery", "Kabupaten Bandung"}, {"PT Sari Pangan Priangan", "Bandung"}},
		products: [10]demoProduct{
			{code: "ES-KOPI-AREN", name: "Es Kopi Susu Gula Aren", category: "Kopi", variant: "Gelas 350 ml", price: 28000, recipe: []demoIngredient{{"Biji Kopi Arabika", "KG", "0.018", 145000}, {"Susu Segar Full Cream", "LITER", "0.15", 19000}, {"Sirup Gula Aren", "LITER", "0.025", 45000}}},
			{code: "AMERICANO", name: "Americano", category: "Kopi", variant: "Gelas 250 ml", price: 22000, recipe: []demoIngredient{{"Biji Kopi Arabika", "KG", "0.018", 145000}}},
			{code: "LATTE", name: "Caffè Latte", category: "Kopi", variant: "Gelas 250 ml", price: 30000, recipe: []demoIngredient{{"Biji Kopi Arabika", "KG", "0.018", 145000}, {"Susu Segar Full Cream", "LITER", "0.18", 19000}}},
			{code: "MATCHA-LATTE", name: "Iced Matcha Latte", category: "Nonkopi", variant: "Gelas 350 ml", price: 34000, recipe: []demoIngredient{{"Bubuk Matcha", "KG", "0.005", 380000}, {"Susu Segar Full Cream", "LITER", "0.18", 19000}}},
			{code: "LEMON-TEA", name: "Es Teh Lemon", category: "Nonkopi", variant: "Gelas 350 ml", price: 20000, recipe: []demoIngredient{{"Teh Hitam", "KG", "0.006", 74000}, {"Lemon Lokal", "KG", "0.04", 28000}}},
			{code: "NASGOR-AYAM", name: "Nasi Goreng Ayam Kampung", category: "Makanan utama", variant: "Porsi reguler", price: 38000, recipe: []demoIngredient{{"Beras Pandan Wangi", "KG", "0.16", 16500}, {"Daging Ayam Fillet", "KG", "0.09", 58000}}},
			{code: "RICEBOWL-SAMBAL", name: "Rice Bowl Ayam Sambal Matah", category: "Makanan utama", variant: "Porsi reguler", price: 42000, recipe: []demoIngredient{{"Beras Pandan Wangi", "KG", "0.16", 16500}, {"Daging Ayam Fillet", "KG", "0.12", 58000}, {"Sambal Matah", "KG", "0.03", 52000}}},
			{code: "KENTANG-GORENG", name: "Kentang Goreng Bumbu Paprika", category: "Camilan", variant: "Porsi 150 g", price: 25000, recipe: []demoIngredient{{"Kentang Potong Beku", "KG", "0.15", 39000}}},
			{code: "BROWNIES", name: "Brownies Cokelat", category: "Camilan", variant: "Potong 65 g", price: 18000, cost: 9900},
			{code: "COLD-BREW", name: "Cold Brew Botolan", category: "Kopi kemasan", variant: "Botol 250 ml", price: 35000, cost: 22000},
		},
	},
	{
		code: "MINIMARKET", name: "Minimarket", kind: models.Retail, prefix: "MKT",
		branches: [3]demoBranch{
			{"KPY", "Pasar Rapi Kopo", "Farhan Saputra", "sales@bathi.test"},
			{"ANT", "Pasar Rapi Antapani", "Nisa Anggraini", "kasir.antapani@bathi.test"},
			{"CIM", "Pasar Rapi Cimahi", "Aulia Nugraha", "kasir.cimahi@bathi.test"},
		},
		suppliers: [2]demoSupplier{{"PT Ritel Pangan Nusantara", "Bandung"}, {"CV Sejahtera Distribusi Cimahi", "Cimahi"}},
		products: [10]demoProduct{
			{code: "AIR-600", name: "Air Mineral 600 ml", category: "Minuman kemasan", variant: "Botol 600 ml", price: 4000, cost: 2500},
			{code: "SUSU-UHT", name: "Susu UHT Cokelat", category: "Minuman kemasan", variant: "Kotak 250 ml", price: 8500, cost: 6200},
			{code: "BERAS-5KG", name: "Beras Pandan Wangi", category: "Sembako", variant: "Karung 5 kg", price: 83000, cost: 69000},
			{code: "MINYAK-1L", name: "Minyak Goreng Sawit", category: "Sembako", variant: "Pouch 1 liter", price: 19500, cost: 15900},
			{code: "MIE-GORENG", name: "Mi Instan Goreng Original", category: "Makanan instan", variant: "Bungkus 85 g", price: 3500, cost: 2600},
			{code: "ROTI-TAWAR", name: "Roti Tawar Gandum", category: "Roti dan camilan", variant: "Bungkus 400 g", price: 24000, cost: 17500},
			{code: "BISKUIT-KELAPA", name: "Biskuit Kelapa", category: "Roti dan camilan", variant: "Bungkus 150 g", price: 12500, cost: 8700},
			{code: "SABUN-450", name: "Sabun Cuci Piring Jeruk Nipis", category: "Kebutuhan rumah", variant: "Isi ulang 450 ml", price: 12500, cost: 9600},
			{code: "TISU-250", name: "Tisu Wajah Dua Lapis", category: "Kebutuhan rumah", variant: "250 lembar", price: 14500, cost: 10500},
			{code: "TEH-350", name: "Teh Melati Siap Minum", category: "Minuman kemasan", variant: "Botol 350 ml", price: 6000, cost: 4200},
		},
	},
	{
		code: "VAPESTORE", name: "Vapestore", kind: models.Retail, prefix: "VPS",
		branches: [3]demoBranch{
			{"SBD", "Ruang Uap Setiabudi", "Rizky Mahendra", "vape-sales@bathi.test"},
			{"TSM", "Ruang Uap Buahbatu", "Maya Kartika", "kasir.buahbatu@bathi.test"},
			{"PST", "Ruang Uap Pasteur", "Bagas Pratama", "kasir.pasteur@bathi.test"},
		},
		suppliers: [2]demoSupplier{{"PT Vapor Niaga Mandiri", "Jakarta Barat"}, {"CV Arus Elektronik Bandung", "Bandung"}},
		products: [10]demoProduct{
			{code: "POD-KIT", name: "Pod Kit Seri S", category: "Perangkat pod", variant: "Kit hitam", price: 245000, cost: 175000},
			{code: "POD-KIT-MINI", name: "Pod Kit Mini Seri M", category: "Perangkat pod", variant: "Kit abu-abu", price: 195000, cost: 135000},
			{code: "CART-08", name: "Kartrid Pod 0,8 Ω", category: "Kartrid dan coil", variant: "Kartrid 2 ml", price: 42000, cost: 27000},
			{code: "CART-12", name: "Kartrid Pod 1,2 Ω", category: "Kartrid dan coil", variant: "Kartrid 2 ml", price: 42000, cost: 27000},
			{code: "COIL-06", name: "Coil Mesh 0,6 Ω", category: "Kartrid dan coil", variant: "Satuan", price: 35000, cost: 22000},
			{code: "LIQ-MANGGA", name: "Liquid Mangga Dingin", category: "Liquid", variant: "Botol 30 ml", price: 95000, cost: 62000},
			{code: "LIQ-VANILA", name: "Liquid Vanila Custard", category: "Liquid", variant: "Botol 60 ml", price: 135000, cost: 89000},
			{code: "CASE-POD", name: "Sarung Silikon Pod Seri S", category: "Aksesori", variant: "Hitam", price: 28000, cost: 15000},
			{code: "LANYARD", name: "Tali Gantungan Pod", category: "Aksesori", variant: "Nilon hitam", price: 22000, cost: 12000},
			{code: "KABEL-C", name: "Kabel USB-C 1 m", category: "Aksesori", variant: "Kabel 1 meter", price: 49000, cost: 28000},
		},
	},
}
