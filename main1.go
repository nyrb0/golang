package main

// import (
// 	"fmt"
// 	"html/template"
// 	"net/http"
// )

// type User struct {
// 	Name       string
// 	Age        uint16
// 	Money      int16
// 	Avg_grades float64
// 	Happiness  float64
// 	Hobbies []string
// }

// func home_page(w http.ResponseWriter, r *http.Request) {
// 	bob := User{ "Nurbolot",12,34,4.4,32,[]string{"Football","Scate","Dance"}}
// 	// bob.setNewName("Alex")
// 	// fmt.Fprint(w, `<h1></h1>`)
// 	tmpl,_ := template.ParseFiles("templates/home_page.html")
// 	tmpl.Execute(w, bob)
// 	}

// func(u User) getAllInfo()string{
// 	return fmt.Sprintf("User name is %s He is %d and he has many equeal:: %d",u.Name,u.Age,u.Money )
// }

// func (u *User) setNewName(newName string){
// 	u.Name = newName
// }


// func contacts_page(w http.ResponseWriter, r *http.Request) {
// 	fmt.Fprint(w, "contacts_page")
// }

// func main1() {
// 	http.HandleFunc("/", home_page)

// 	http.HandleFunc("/contacts/", contacts_page)

// 	fmt.Println("server started :8080")

// 	http.ListenAndServe(":8080", nil)
// }
