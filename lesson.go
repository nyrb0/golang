package main

import "fmt"

// func main() {
// 	var arr [3]int

// 	arr[0] = 45
// 	arr[1] = 2
// 	arr[2] = 4

// 	fmt.Println(arr[1])

// 	nums:= [3]float64 {12.3,3.4,92.1}

// 	for i,value:= range nums{
// 		fmt.Println(value,i)
// 	}

// }

// ==== miltuplate return values =====

// func main(){
// 	a := 2
// 	b := 32

// 	res1 ,res2 := summ(a,b)
// 	fmt.Println(res1,res2 )
// }

// func summ( a int, b int)(int,error) {
// 	if b == 0{
// 		return 0,fmt.Errorf("Деление на 0")
// 	}
// 	var res int
// 	res  = a+b
// 	return res,nil
// }

// ===== Замыкания =====
// func counter() func()int{
// 	x:= 0

// 	return func() int{
// 		x++
// 		return x
// 	}
// }

// func main(){
// 	c:= counter()

// 	fmt.Println(c())
// 	fmt.Println(c())
// 	fmt.Println(c())
// 	fmt.Println(c())
// 	fmt.Println(c())
// }

// func one (){
// 	fmt.Println("1")
// }

// func two (){
// 	fmt.Println("2")
// }

// func main(){
// 	defer fmt.Println("3")
// 	defer fmt.Println("4")
// 	defer two()
// 	one()
// }

// func main(){

// 	x:= 0

// 	pointer(&x)
// 	pointer(&x)
// 	pointer(&x)
// 	pointer(&x)
// 	pointer(&x)
// 	pointer(&x)
// 	pointer(&x)
// 	pointer(&x)

// 	fmt.Println(x)
// }

// func pointer(x *int){
// 	*x++
// }

// type User struct{
// 		name string
// 		age int
// }
// func (u User) sayHello() string{
// 	return "Hello " + u.name
// }
// func (u User) printName() {
// 	fmt.Println(u.name)
// }
// func (u User) printAge() {
// 	fmt.Println(u.age)
// }
// func (u *User) changeAge(sum int) {
// 	u.age = u.age + sum

// }
// func main(){

// 	user := User{"Nurbolot",32}

// 	fmt.Println(user.sayHello())
// 	user.printName()
// 	user.printAge()
// 	user.changeAge(8)
// 	user.printAge()

// }


func oparate(a int, b int, actions func(a int, b int,o string) int) int{
	return actions(a,b,"+")
}

func sum(a int, b int, operator string) int {

	if operator == "+" {
		return a + b
	} else if operator == "-" {
		return a - b
	} else if operator == "*" {
		return a * b
	}

	return 0
}

func lesson (){
	a:= 3
	b:= 3
	
	

	fmt.Println(oparate(a,b, sum))
}