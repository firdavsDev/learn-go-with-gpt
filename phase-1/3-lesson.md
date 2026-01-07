### Functions, return values va **multiple return**

*(Python’da yo‘q, Go’da markaziy tushuncha)*

Bu darsdan keyin sen Go error handling’ni tushunishga tayyor bo‘lasan. Chunki Go’dagi hamma jiddiy funksiyalar **kamida 2 ta qiymat qaytaradi**.

---

## 1️⃣ Oddiy function (Python vs Go)

### Python’da:

```python
def add(a, b):
    return a + b
```

---

### Go’da:

```go
func add(a int, b int) int {
    return a + b
}
```

Farqlar:

* argumentlar tipi majburiy
* return tipi oxirida yoziladi
* `:` yo‘q, `{}` bor

Go bu yerda seni majbur qiladi:

> “Nima kelyapti va nima qaytadi — aniq bo‘lsin.”

---

## 2️⃣ Bir nechta qiymat qaytarish (Go’ning super kuchi)

### Go’da:

```go
func divide(a int, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

Bu yerda:

* function **2 ta qiymat** qaytaryapti
* biri natija
* biri error

### Chaqarish:

```go
result, err := divide(10, 2)
if err != nil {
    fmt.Println(err)
    return
}
fmt.Println(result)
```

---

### Python’da bu qanday edi?

```python
try:
    result = a / b
except ZeroDivisionError:
    ...
```

Farq:

* Python — exception bilan sakraydi
* Go — **error’ni qo‘lingga beradi**

👉 Go seni majbur qiladi:

> “Xatoni ko‘rdingmi? Endi javobgarlik sendan.”

---

## 3️⃣ Error — oddiy interface (bu juda muhim)

Go’da `error` — bu class emas.

```go
type error interface {
    Error() string
}
```

Ya’ni:

* `error` = interface
* bu OOP magic emas
* juda sodda

Django’dagi:

* `ValidationError`
* `PermissionDenied`
* `DoesNotExist`

Go’da:

* hammasi oddiy `error`
* tip emas, **xulq** muhim

---

## 4️⃣ Early return — Go style (Django devlar uchun og‘ir joy)

Python’da:

```python
if not user:
    raise Exception("user not found")

do_something()
```

Go’da:

```go
if user == nil {
    return errors.New("user not found")
}

doSomething()
```

Go kodlari ko‘p `if err != nil` bilan to‘la bo‘ladi.

Bu:

* xunuk ko‘rinadi
* lekin production’da juda o‘qiladigan

👉 Go’da nesting yomon ko‘riladi.
Early return — bu best practice.

---

## 5️⃣ Named return values (ehtiyot bilan)

Go ruxsat beradi:

```go
func calc(a int) (result int, err error) {
    if a < 0 {
        err = errors.New("negative")
        return
    }
    result = a * 2
    return
}
```

Bu:

* chiroyli ko‘rinadi
* lekin production’da kam ishlatiladi

Sabab:

* o‘qish qiyin
* yashirin state

👉 Django’dan kelganlar buni sevib qoladi, lekin men ogohlantiraman.

---

## 6️⃣ Struct method + return (real hayotga yaqin)

Oldingi darsdagi `Product` ni olaylik.

```go
func (p Product) DiscountedPrice(percent int) (float64, error) {
    if percent <= 0 || percent > 100 {
        return 0, errors.New("invalid percent")
    }
    return p.Price * float64(100-percent) / 100, nil
}
```

Bu:

* business logic
* error handling
* model behavior

Django’da bu:

* model method yoki service’da bo‘lardi

---

## 7️⃣ Python devlar qiladigan xatolar (bu bosqichda)

1️⃣ Error’ni ignore qilish:

```go
result, _ := divide(10, 0) // ❌
```

Bu production gunoh.

2️⃣ Exception qidirish
Go’da exception yo‘q (panic bor, lekin u boshqa mavzu).

3️⃣ Juda uzun function yozish
Go kichik, aniq function’larni yaxshi ko‘radi.

---

## 8️⃣ Mini amaliy mashq

`User` struct uchun:

* `CanLogin()` method yoz
* agar `IsActive == false` bo‘lsa → error qaytarsin
* aks holda `true, nil`

Bu seni **middleware va auth** tushunishga tayyorlaydi.

