# Learn Go + Gin (for Django Developers)

Bu repository **Python / Django tajribasiga ega backend dasturchilar** uchun mo‘ljallangan **amaliy Go + Gin darsligi**.

Bu yerda Go:

* “Hello world” bilan emas
* **real backend fikrlash**, production yondashuv bilan o‘rgatiladi

Har bir tushuncha **Django bilan solishtirib**, real API yozish orqali tushuntiriladi.

---

## 🎯 Learning Goal

Bosqichma-bosqich quyidagi natijaga kelamiz:

* Go tilini **nol bilimdan** o‘rganish (Django mindset bilan)
* Gin framework yordamida **production-ready REST API** yozish
* GORM + migrations bilan ishlash
* JWT authentication
* Docker + production setup
* Test yozish
* Oxirida **shu loyihani Fiber’da qayta yozib**, Gin vs Fiber solishtirish

---

## 👤 Kimlar uchun?

Agar siz:

* Python bilsangiz
* Django / DRF bilan backend qilgan bo‘lsangiz
* Go’ni “to‘g‘ri” o‘rganmoqchi bo‘lsangiz
* Tutorial emas, **real engineering** xohlasangiz

→ bu repository aynan siz uchun.

---

## 🧠 O‘rganish yondashuvi

* Har bir mavzu **Django bilan solishtiriladi**
* Nazariya minimum, **amaliyot maksimum**
* “Nega shunday qilinyapti?” savoliga doim javob bor
* Python devlar qiladigan xatolar alohida ko‘rsatiladi
* Production’da ishlaydigan strukturaga e’tibor beriladi

---

## 📚 Roadmap

### Phase 1 — Go Language Basics (Django dev uchun)

| Lesson | Mavzu                                                        |
| ------ | ------------------------------------------------------------ |
| 1      | Go falsafasi, project struktura, `main.go`                   |
| 2      | Variables, types, `struct` (Django model bilan solishtirish) |
| 3      | Functions, return values, **multiple return**                |
| 4      | **Pointers** — Go’ning yuragi                                |
| 5      | Error handling, custom errors, `panic`                       |
| 6      | Interfaces (abstract base class o‘rniga)                     |

---

### Phase 2 — Gin Framework Fundamentals

* Gin nima va `net/http` bilan aloqasi
* Routing (Django `urls.py` vs Gin)
* Middleware (Django middleware vs Gin)
* `gin.Context` vs Django request/response
* JSON handling

---

### Phase 3 — ORM & Database (Django mindset)

* GORM bilan ishlash
* Django ORM vs GORM
* Model relationships
* Query yozish farqlari

---

### Phase 4 — Migrations

* `golang-migrate`
* Migration file’lar qanday ishlaydi
* Django `makemigrations` bilan taqqoslash

---

### Phase 5 — CRUD API (Best Practices)

* Real entity (User / Product)
* Layered architecture:

  * handlers
  * services
  * repositories
* Validation (Django serializer vs Go struct)

---

### Phase 6 — Authentication (JWT)

* JWT’ni noldan implement qilish
* Auth middleware
* Token flow
* DRF JWT bilan solishtirish

---

### Phase 7 — Configuration & Environment

* `.env`
* config struct’lar
* Django `settings.py` vs Go config

---

### Phase 8 — Docker & Production

* Go Dockerfile
* docker-compose (API + DB)
* Django + Gunicorn bilan taqqoslash
* Go build vs Python runtime

---

### Phase 9 — Testing & Clean Code

* Go unit test’lar
* `testing` package
* pytest vs Go testing
* Project cleanup

---

### Phase 10 — Fiber bilan qayta yozish

* Gin vs Fiber
* Syntax
* Performance
* Ecosystem
* Qaysi biri qachon ishlatiladi

---

## 📂 Repository Strukturasi (bosqichma-bosqich rivojlanadi)

```text
.
├── phase-1/
│   ├── lesson-1/
│   ├── lesson-2/
│   └── ...
├── phase-2/
├── phase-3/
├── cmd/
├── internal/
├── migrations/
├── docker/
├── go.mod
└── main.go
```

> Strukturasi Django’dagi `project / apps` konsepsiyasiga o‘xshash, lekin Go’ga mos.

---

## ⚠️ Django Developer’lar uchun ogohlantirish

* Go’da **magic yo‘q**
* Struct — class emas
* Pointer’ni tushunmasangiz, Go tushunilmaydi
* Error handling — majburiy
* Framework emas, **til markazda**

Bu repository aynan shu mental o‘tishni osonlashtirish uchun yozilgan.

---

## 🚀 Qanday boshlash?

```bash
git clone <repo-url>
cd project
go run main.go
```

Har bir lesson alohida folderda, **ketma-ket o‘rganish tavsiya qilinadi**.

---

## 📌 Eslatma

Bu loyiha:

* tutorial emas
* copy-paste emas
* real engineering yondashuvi
* Django tajribasiga ega dasturchilar uchun mo‘ljallangan

Agar oxirigacha borsangiz — Go backend sizi qo‘rqitmaydi.
---