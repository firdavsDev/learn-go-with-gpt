package main

import "fmt"

/*
Product struct yarat
field’lar: ID, Name, Price, IsActive
IsExpensive() method yoz (price > 1

Mahsulotlar slice'i yarat (kamida 3 ta product)
Loop bilan barcha mahsulotlarni ko'rib chiq
Agar mahsulot qimmat bo'lsa, "Expensive" deb chiqar
Aks holda "Affordable" deb chiqar
Faol bo'lmagan mahsulotlarni o'tkazib yubor (continue)

*/

/* Mavjud typelar
int       // butun son
float64   // kasr
string
bool
*/

var name string = "Davronbek"
var age int = 20

// isAdult := age > 18 := is only works inside function

// if we add json after type it converted to serializer
type Product struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Price    float64
	IsActive bool
}

// function return bool
func (p Product) IsExpensive() bool {
	if p.Price > 10 {
		return true
	}
	return false
}

func main() {
	p := Product{
		ID:       1,
		Name:     "Iphone",
		Price:    15.5,
		IsActive: true,
	}
	p2 := Product{
		ID:       2,
		Name:     "Samsung",
		Price:    15.5,
		IsActive: true,
	}
	p3 := Product{
		ID:       3,
		Name:     "Xiomi",
		Price:    15.5,
		IsActive: true,
	}
	p4 := Product{
		ID:       4,
		Name:     "Redmi",
		Price:    9,
		IsActive: true,
	}
	// create msaive here
	products := []Product{p, p2, p3, p4}

	// for loop
	for index, product := range products {
		if product.IsActive && !product.IsExpensive() {
			fmt.Println("We have cheap phones")
			fmt.Println(index, "-", product)
		}
	}
	fmt.Println("----------------")
	fmt.Println(name)
	fmt.Println(age)
	isAdult := age > 18 // := only works inside functions
	fmt.Println(isAdult)

}
