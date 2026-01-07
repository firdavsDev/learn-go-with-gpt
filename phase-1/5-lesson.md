## Phase 1 — Lesson 5

## Error handling (chuqurroq) + panic

*(Exception’larni unutamiz, nazoratni olamiz)*

Go’da error handling — bu feature emas, **falsafa**.

---

## 1️⃣ Django exception modeli (eslab olamiz)

Django’da:

```python
def get_user(id):
    user = User.objects.get(id=id)  # topilmasa exception
    return user
```

Bu yerda:

* xato yashirin
* control flow sakraydi
* o‘qiyotgan odam xatoni ko‘rmaydi

---

## 2️⃣ Go modeli — xato ko‘z oldida

```go
func GetUser(id int) (User, error) {
    user, err := repo.FindByID(id)
    if err != nil {
        return User{}, err
    }
    return user, nil
}
```

Bu:

* aniq
* bashorat qilinadigan
* production’da debugging oson

👉 Go shuni deydi:
**“Xato bo‘lishi mumkin bo‘lsa, yashirma.”**

---

## 3️⃣ `if err != nil` — nega bu Go’da ko‘p?

Python devlar aytadi:

> “Bu juda verbose!”

To‘g‘ri. Lekin:

* code o‘qiyotgan odam xatoni darhol ko‘radi
* stack trace yo‘qolmaydi
* xatoni kim hal qilishi aniq

Bu — **maintenance uchun oltin**.

---

## 4️⃣ Error wrapping (production’da juda muhim)

Go’da:

```go
return fmt.Errorf("get user failed: %w", err)
```

Bu:

* error’ni yo‘qotmaydi
* ustiga kontekst qo‘shadi

Django’da:

* ko‘pincha exception qayta tashlanadi
* asl sabab yo‘qoladi

Go’da esa:

* sabablar zanjiri saqlanadi

---

## 5️⃣ Custom error’lar (Django’dagi ValidationError o‘rniga)

```go
var ErrUserNotFound = errors.New("user not found")
```

Keyin:

```go
if errors.Is(err, ErrUserNotFound) {
    // 404 qaytaramiz
}
```

Bu:

* `isinstance()` ga o‘xshaydi
* lekin ancha soddaroq

---

## 6️⃣ panic nima? (va qachon ishlatmaslik kerak)

`panic` — bu Go’dagi exception’ga eng yaqin narsa.

```go
panic("something very wrong")
```

Lekin:

👉 **Rule**:

* panic = dastur davom eta olmaydi
* user xatosi uchun panic ❌
* DB ulanmayapti → panic ❌
* config yo‘q → panic ✅

Django’da:

* production’da exception ko‘p hollarda yashiriladi
  Go’da:
* panic = bug

---

## 7️⃣ recover (lekin ehtiyot bo‘l)

Gin ichida panic’lar:

* middleware orqali ushlanadi
* server o‘chmaydi

Lekin:

* panic’ni business logic’da ishlatma
* bu antipattern

---

## 8️⃣ Gin handler’da error oqimi (preview)

```go
func GetUser(c *gin.Context) {
    user, err := service.GetUser(id)
    if err != nil {
        c.JSON(404, gin.H{"error": err.Error()})
        return
    }
    c.JSON(200, user)
}
```

Bu:

* exception yo‘q
* hamma narsa aniq
* response qayerda qaytishi ko‘rinib turibdi

Django’da bu:

* middleware + exception handler’da yashiringan

---

## 9️⃣ Python devlar qiladigan xatolar (bu bosqichda)

1️⃣ panic bilan ishlash
→ production halokat

2️⃣ error’ni string bilan solishtirish
→ `errors.Is` ishlat

3️⃣ error’ni log qilmasdan yutib yuborish
→ debugging azobi

---

## 🔟 Mini amaliy mashq

* `ErrUnauthorized` degan custom error yarat
* `Login()` function yoz:

  * agar password noto‘g‘ri → shu error qaytsin
* handler’da 401 qaytar

Bu seni **auth** mavzusiga tayyorlaydi.
