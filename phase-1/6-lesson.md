## Phase 1 — Lesson 6

## Interfaces

*(Django abstract base class + dependency inversion)*

Agar sen interface’ni tushunsang:

* service / repository ajratish oson
* testing 10x oson
* Gin project tartibli bo‘ladi

Go backend’larining sifati **interface bilan o‘lchanadi**.

---

## 1️⃣ Django’da interface qayerda yashiringan?

Django’da:

```python
class PaymentGateway(ABC):
    @abstractmethod
    def pay(self, amount):
        pass
```

Keyin:

```python
class StripeGateway(PaymentGateway):
    ...
```

Sen buni yozgansan, lekin:

* majburiy emas edi
* ko‘p joyda ishlatilmadi

---

## 2️⃣ Go’da interface — juda sodda

```go
type PaymentGateway interface {
    Pay(amount int) error
}
```

Bo‘ldi. Hech qanday `implements` yo‘q.

👉 **Go qoidasi**:
Agar struct interface method’larini bajarsa — u avtomatik implement qiladi.

Bu Django’dan kelgan odam uchun **mind-blowing**.

---

## 3️⃣ Struct interface’ni qanday “implement” qiladi?

```go
type StripeGateway struct {}

func (s StripeGateway) Pay(amount int) error {
    return nil
}
```

Hech qayerda:

```go
implements PaymentGateway
```

yo‘q.

Lekin bu ishlaydi.

👉 Go’da **behavior muhim**, inheritance emas.

---

## 4️⃣ Real backend misol (repository pattern)

Django’da ko‘pincha:

```python
User.objects.get(id=1)
```

Go’da production’da:

```go
type UserRepository interface {
    FindByID(id int) (User, error)
}
```

Keyin:

```go
type GormUserRepository struct {
    db *gorm.DB
}

func (r GormUserRepository) FindByID(id int) (User, error) {
    ...
}
```

---

## 5️⃣ Service interface’ga bog‘lanadi (MUHIM)

```go
type UserService struct {
    repo UserRepository
}
```

Bu:

* Django’dagi service layer
* lekin ORM’ga qattiq bog‘lanmagan

👉 Ertaga:

* GORM → SQLX
* PostgreSQL → MySQL

service o‘zgarmaydi.

---

## 6️⃣ Testing nima uchun osonlashadi?

Test uchun fake repo yozasan:

```go
type FakeUserRepo struct {}

func (f FakeUserRepo) FindByID(id int) (User, error) {
    return User{ID: 1, Name: "Test"}, nil
}
```

Service’ga shuni berasan.

Django’da:

* mock
* patch
* settings bilan o‘ynash

Go’da:

* oddiy struct

---

## 7️⃣ Interface qayerda bo‘lishi kerak?

👉 **Go qoidasi**:

> Interface’ni uni ishlatadigan joyga yaqin yoz.

Bu Django’dan kelganlar uchun g‘alati, lekin:

* coupling kamayadi
* code tabiiy bo‘ladi

---

## 8️⃣ Python devlar qiladigan xatolar

1️⃣ Juda katta interface yozish
→ Go’da interface kichik bo‘lishi kerak

2️⃣ Interface’ni oldindan taxmin qilish
→ ehtiyoj bo‘lganda yoz

3️⃣ Django inheritance modelini ko‘chirish
→ Go buni yoqtirmaydi

---

## 9️⃣ Mini amaliy mashq

* `ProductRepository` interface yoz
* `FindAll()` method qo‘sh
* fake implementatsiya yoz

Bu seni **Gin + CRUD**ga to‘liq tayyorlaydi.

---

## Phase 1 tugadi 🎯

Endi sen:

* Go sintaksisini bilasan
* pointer tushunchasini tushunding
* error va interface bilan fikrlaysan

Bu — **haqiqiy backend poydevori**.

