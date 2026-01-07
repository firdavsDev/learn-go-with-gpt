### Variables, Types va Struct

*(Django’dagi models.py ni tushunishdan oldingi poydevor)*

Bu darsda sen Go’da **ma’lumot qanday yashaydi** degan savolga javob olasan. Python’dan kelganlar uchun bu joy juda muhim, chunki bu yerda Go va Python butunlay boshqa dunyo.

---

## 1️⃣ Variable e’lon qilish (Python vs Go)

### Python’da:

```python
age = 25
name = "Ali"
```

Python’da:

* tip yo‘q
* runtime’da aniqlanadi
* xato kech chiqadi

---

### Go’da (2 xil usul bor)

#### 1-usul: aniq tip bilan (production’da ko‘p ishlatiladi)

```go
var age int = 25
var name string = "Ali"
```

Bu yerda:

* `int`, `string` — tiplar
* kompilyator oldindan tekshiradi

---

#### 2-usul: short syntax (eng ko‘p ishlatiladi)

```go
age := 25
name := "Ali"
```

Bu:

* faqat function ichida ishlaydi
* Go tipni o‘zi aniqlaydi
* lekin **dinamik emas**

👉 Python bilan farq:
Go tipni bir marta belgilaydi va **endi o‘zgartirib bo‘lmaydi**.

```go
age := 25
age = "twenty five" // ❌ compile error
```

Python’da bu yurardi. Go’da yo‘q.

---

## 2️⃣ Primitive types (Django dev uchun kerakli minimum)

Go’da backend uchun eng muhimlari:

```go
int       // butun son
float64   // kasr
string
bool
```

Masalan:

```go
isActive := true
price := 99.9
```

👉 Django’da sen bu haqda o‘ylamasding. Go’da esa bu **majburiy**.

---

## 3️⃣ Struct — Go’dagi eng muhim tushuncha

Agar bitta narsani eslab qolsang, shu bo‘lsin:

> **Go’da class yo‘q. Struct + method = class**

### Django model:

```python
class User(models.Model):
    name = models.CharField(max_length=100)
    age = models.IntegerField()
```

---

### Go struct:

```go
type User struct {
    Name string
    Age  int
}
```

Farqlar:

* `type User struct` — yangi tip
* Field’lar katta harf bilan → public
* Hech qanday magic yo‘q

---

### Struct yaratish

```go
user := User{
    Name: "Ali",
    Age:  25,
}
```

Python’dagi:

```python
user = User(name="Ali", age=25)
```

O‘xshash, lekin Go’da **hamma narsa aniq**.

---

## 4️⃣ Struct methodlari (class method o‘rniga)

Python:

```python
class User:
    def is_adult(self):
        return self.age >= 18
```

---

Go:

```go
func (u User) IsAdult() bool {
    return u.Age >= 18
}
```

Bu yerda yangi tushuncha bor:

```go
(u User)
```

Bu — **receiver** deyiladi.
`self` ga o‘xshaydi, lekin bu **qiymat nusxasi**.

Bu joyda Python devlar ko‘p xato qiladi — keyingi darsda pointer bilan bog‘laymiz.

---

## 5️⃣ Struct va JSON (API uchun juda muhim)

Gin bilan ishlaganda bu joy har kuni chiqadi.

```go
type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}
```

Bu:

* struct tag deyiladi
* Django serializer’dagi `fields` ga o‘xshaydi

Python’da:

```python
class UserSerializer(serializers.ModelSerializer):
    class Meta:
        fields = ("id", "name")
```

Go’da:

* alohida serializer yo‘q
* struct = model + serializer

👉 Bu soddalik **katta kuch**.

---

## 6️⃣ If-else shartlari (Python vs Go)

### Python'da:

```python
if age >= 18:
    print("Adult")
elif age >= 13:
    print("Teenager")
else:
    print("Child")
```

---

### Go'da:

```go
if age >= 18 {
    fmt.Println("Adult")
} else if age >= 13 {
    fmt.Println("Teenager")
} else {
    fmt.Println("Child")
}
```

Farqlar:

* `()` qavs kerak emas
* `{}` jingalak qavs **majburiy**
* `elif` emas, `else if`

---

### Go'dagi maxsus if syntax

Go'da if ichida o'zgaruvchi e'lon qilish mumkin:

```go
if score := getScore(); score >= 90 {
    fmt.Println("Excellent")
}
// score bu yerda mavjud emas
```

Bu juda qulay — o'zgaruvchi faqat if block ichida yashaydi.

Python'da:

```python
score = get_score()
if score >= 90:
    print("Excellent")
# score hali ham mavjud
```

👉 Go'da scope **aniqroq**.

---

## 7️⃣ Loop'lar (Python'dagi for, while → Go'da faqat for)

Go'da **faqat `for` loop bor**. `while` yo'q!

### 1-usul: Klassik for loop (Python'dagi range ga o'xshash)

Python:

```python
for i in range(5):
    print(i)
```

Go:

```go
for i := 0; i < 5; i++ {
    fmt.Println(i)
}
```

Bu:

* `i := 0` — boshlang'ich
* `i < 5` — shart
* `i++` — har safar oshirish

---

### 2-usul: While loop o'rniga

Python:

```python
count = 0
while count < 5:
    print(count)
    count += 1
```

Go:

```go
count := 0
for count < 5 {
    fmt.Println(count)
    count++
}
```

👉 `for` bilan shart yozasan — `while` bo'lib qoladi!

---

### 3-usul: Infinite loop

Python:

```python
while True:
    process()
```

Go:

```go
for {
    process()
}
```

Serverlarda ko'p ishlatiladi.

---

### 4-usul: Range bilan (slice/array uchun)

Python:

```python
names = ["Ali", "Vali", "Sobir"]
for name in names:
    print(name)
```

Go:

```go
names := []string{"Ali", "Vali", "Sobir"}
for index, name := range names {
    fmt.Println(index, name)
}
```

Agar index kerak bo'lmasa:

```go
for _, name := range names {
    fmt.Println(name)
}
```

`_` — bu "kerak emas" degan ma'no. Go'da ishlatilmagan o'zgaruvchi — xato!

---

### Break va Continue

Python va Go'da bir xil:

```go
for i := 0; i < 10; i++ {
    if i == 5 {
        break  // loop'dan chiqish
    }
    if i%2 == 0 {
        continue  // keyingisiga o'tish
    }
    fmt.Println(i)
}
```

---

## 8️⃣ Python devlar qiladigan xatolar (bu darsda)

1️⃣ Struct'ni class deb o'ylash
Yo'q. Struct — data, behavior keyin qo'shiladi.

2️⃣ Hamma joyda `:=` ishlatish
Production'da `var` bilan tipni aniq ko'rsatish ko'pincha yaxshiroq.

3️⃣ Kichik harf bilan field yozish
Gin JSON'ga chiqarmaydi → debugging jahannam.

4️⃣ If'da `()` qavs qo'yish
Go'da kerak emas va kod review'da tanqid qilinadi.

5️⃣ `while` qidirish
Go'da yo'q — `for` yetarli.

6️⃣ Loop'da ishlatilmagan o'zgaruvchi qoldirish
Go compile qilmaydi → `_` dan foydalaning.

---

## 9️⃣ Mini amaliy mashq (majburiy)

`main.go` ichida:

**Qism 1: Struct va methodlar**
* `Product` struct yarat
* field'lar: ID, Name, Price, IsActive
* `IsExpensive()` method yoz (price > 100)

**Qism 2: If-else va loop**
* Mahsulotlar slice'i yarat (kamida 3 ta product)
* Loop bilan barcha mahsulotlarni ko'rib chiq
* Agar mahsulot qimmat bo'lsa, "Expensive" deb chiqar
* Aks holda "Affordable" deb chiqar
* Faol bo'lmagan mahsulotlarni o'tkazib yubor (continue)

---

