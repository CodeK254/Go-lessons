package products

type Product struct{
	ID int `json:"id"`
	Name string `json:"name"`
	Category string `json:"category"`
	Subcategory string `json:"subcategory"`
	Price float32 `json:"price"`
	Description string `json:"description"`
}