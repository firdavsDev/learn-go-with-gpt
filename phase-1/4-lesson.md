## Pointers — Go’ning yuragi

*(Python’dagi reference illusion’ni sindiramiz)*

Agar sen pointer’ni tushunsang:

* struct methodlar
* GORM
* Gin handler’lar
* performance

hammasi joyiga tushadi.

---

## 1️⃣ Muammo nimada? (Python miyasi bilan qaraymiz)

Python’da buni yozganingda:

```python
def change_name(user):
    user.name = "Ali"

u = User(name="Vali")
change_name(u)
print(u.name)  # Ali
```

Sen o‘ylaysan:

> “Function ichida o‘zgardi, tashqarida ham o‘zgardi.”

Lekin bu **Python’ning reference modeli**. Sen hech qachon `&` yoki `*` ko‘rmading. Magic bor.

Go’da magic yo‘q.

---

## 2️⃣ Go’da struct — default bo‘yicha nusxa

```go
type User struct {
    Name string
}
```

```go
func changeName(u User) {
    u.Name = "Ali"
}

func main() {
    user := User{Name: "Vali"}
    changeName(user)
    fmt.Println(user.Name)
}
```

👉 Natija:

```text
Vali
```

💥 BOOM.

Sabab:

* `u User` → **nusxa**
* Go struct’ni ko‘chiradi
* original o‘zgarmaydi

Django devlar aynan shu joyda yiqiladi.

---

## 3️⃣ Pointer nima? (oddiy analogiya)

Tasavvur qil:

* Struct — uy
* Pointer — uyning manzili

Agar sen:

* uyni ko‘chirsang → yangi uy
* manzilni bersang → o‘sha uy

---

## 4️⃣ Pointer bilan ishlash

### Pointer qabul qiladigan function

```go
func changeName(u *User) {
    u.Name = "Ali"
}
```

Chaqarish:

```go
user := User{Name: "Vali"}
changeName(&user)
fmt.Println(user.Name)
```

👉 Natija:

```text
Ali
```

Bu yerda:

* `*User` → pointer
* `&user` → manzil

---

## 5️⃣ `*` va `&` ni ochamiz

```go
&user   // user ning xotiradagi manzili
*ptr    // manzildagi qiymat
```

Lekin Go aqlli:

```go
u.Name
```

deb yozsang ham,
agar `u` pointer bo‘lsa, avtomatik dereference qiladi.

👉 Shuning uchun Go pointer bilan ishlash C kabi qo‘rqinchli emas.

---

## 6️⃣ Method receiver: value vs pointer (JUDA MUHIM)

### Value receiver (nusxa)

```go
func (u User) Deactivate() {
    u.IsActive = false
}
```

Bu ishlamaydi.

---

### Pointer receiver (to‘g‘risi)

```go
func (u *User) Deactivate() {
    u.IsActive = false
}
```

Django bilan solishtirish:

* `self` → doim reference
* Go’da → sen tanlaysan

👉 Rule:

* o‘zgartiradigan method → pointer
* o‘qiydigan method → value

---

## 7️⃣ Nega GORM hamma joyda pointer ishlatadi?

```go
db.First(&user)
db.Create(&user)
```

Sabab:

* GORM struct’ni **to‘ldiradi**
* agar nusxa bersang → tashqarida yo‘qoladi

Django ORM’da buni sezmagansan, chunki ORM sen uchun yashirgan.

---

## 8️⃣ Pointer = performance

Go’da:

* struct katta bo‘lsa
* nusxa olish qimmat

Pointer:

* tez
* xotira tejamkor

Shuning uchun production Go kodlarida pointer ko‘p.

---

## 9️⃣ Python devlar qiladigan eng katta xatolar

1️⃣ Hamma joyda value receiver ishlatish
→ state o‘zgarmaydi

2️⃣ Pointer’dan qo‘rqish
→ Go’ni tushunmay yurish

3️⃣ “Bu Django’da ishlardi” deyish
→ Go Django emas

---

## 🔟 Mini amaliy mashq (juda muhim)

`Product` struct:

* `Deactivate()` method yoz
* `IsActive` ni `false` qilsin
* pointer receiver ishlat

Agar pointer ishlatmasang — ishlamaydi.

---

## Bu darsdan keyin sen nimani tushunding?

* Go **nusxa bilan ishlaydi**
* Pointer — nazorat
* Magic yo‘q, lekin aniqlik bor
