### Lesson 1 — Go nima va u qanday fikrlaydi? (Mental model)

Python/Django’dan kelgan odamlar Go’da eng ko‘p qiynaladigan joy — **sintaksis emas, tafakkur**.

### 1️⃣ Go falsafasi (Django bilan solishtiramiz)

**Python / Django**:

* Dinamik til
* “Hamma narsa obyekt”
* Runtime’da xatolar chiqishi normal
* Magic ko‘p (ORM, serializers, signals)
* Tez yoziladi, sekinroq ishlaydi

**Go**:

* Statik til
* Aniq tiplar
* Kompilyatsiya vaqtida xato = yaxshi xato
* Magic deyarli yo‘q
* Sekin yoziladi, juda tez ishlaydi

👉 **Muhim fikr**:
Go seni “aqlli” emas, **aniq** bo‘lishga majbur qiladi. Django seni erkalatadi, Go esa tarbiyalaydi.

---

### 2️⃣ Go project struktura (Django project bilan taqqoslash)

Django’da odatda:

```text
project/
  manage.py
  project/
    settings.py
    urls.py
    wsgi.py
  app/
    models.py
    views.py
    serializers.py
```

Go’da esa **bitta kirish nuqtasi bor**:

```text
project/
  go.mod
  main.go
```

Bu juda muhim farq.

#### main.go — bu nima?

Django’da:

```bash
python manage.py runserver
```

Go’da:

```bash
go run main.go
```

Ya’ni **main.go = Django’dagi manage.py + wsgi**.

---

### 3️⃣ Birinchi minimal Go dastur

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go")
}
```

Keling, qatorma-qator ajratamiz.

#### `package main`

Django’da:

* project, app tushunchalari bor

Go’da:

* **hamma narsa package**
* `main` — bu **entry package**
* faqat `main` package’da `main()` bo‘lishi mumkin

👉 `package` ≈ Django’dagi module, lekin qat’iyroq.

---

#### `import "fmt"`

Python’da:

```python
import os
from django.http import JsonResponse
```

Go’da:

```go
import "fmt"
```

* `fmt` — standard library
* `Println` — public funksiya (`P` katta harf!)

👉 **Go qoidasi**:
Katta harf = public
Kichik harf = private

Django’da buni `__all__` yoki convention bilan qilardik, Go’da tilning o‘zi majbur qiladi.

---

#### `func main()`

Python:

```python
def main():
    pass
```

Go:

```go
func main() {
}
```

* `func` — function
* argument va return type har doim aniq bo‘ladi
* `main()` hech qachon argument olmaydi

---

### 4️⃣ Go’da “magic” yo‘q (bu yaxshi)

Django’da:

* settings avtomatik yuklanadi
* middleware avtomatik ulanadi
* ORM avtomatik migratsiya qiladi

Go’da:

* hech narsa avtomatik emas
* o‘zing chaqirmasang — ishlamaydi

Bu boshida noqulay, lekin **production’da nazorat beradi**.

---

### 5️⃣ Python devlar qiladigan 3 ta katta xato (ogohlantirish)

1️⃣ **“Go’ni Python kabi yozaman”**
Yo‘q. Bu eng tez yo‘li — yomon kodga.

2️⃣ **Xatolarni e’tiborsiz qoldirish**
Go’da `error` — markaziy tushuncha. Keyingi darsda ko‘ramiz.

3️⃣ **Framework’ga yopishib olish**
Gin — bu Django emas. U faqat router + middleware.

---

### 6️⃣ Hozirgi bosqichdagi vazifa (real ish)

Bugun sen:

* Go o‘rnatilganini tekshir
* `hello-go` nomli folder och
* yuqoridagi `main.go` ni ishga tushir

