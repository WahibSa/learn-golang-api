package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

type Book struct {
	Id 		int 		`json:"id"`
	Title 	string 	`json:"title"`
	Author 	string 	`json:"author"`
	Year 		int 		`json:"year"`
}

var books = []Book{
	{Id: 1, Title: "1984", Author: "George Orwell", Year: 1949},
	{Id: 2, Title: "To Kill a Mockingbird", Author: "Harper Lee", Year: 1960},
	{Id: 3, Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", Year: 1925},
}

func main(){
	http.HandleFunc("/book", bookHandler)
	http.HandleFunc("/book/", bookHandlerById)
	http.HandleFunc("/book/query", bookHandlerQueryParams)
	http.HandleFunc("/book/post", handlePost)

	fmt.Println("Server is running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func bookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(books)
}

func bookHandlerById(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Path[len("/book/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID must be number", http.StatusBadRequest)
		return
	}

	for _, book := range books {
		if book.Id == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(book)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
	
}

func bookHandlerQueryParams(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID must be number", http.StatusBadRequest)
		return
	}

	for _, book := range books {
		if book.Id == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(book)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}

func handlePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var newBook Book
	err := json.NewDecoder(r.Body).Decode(&newBook);
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	newBook.Id = len(books) + 1
	books = append(books, newBook)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(newBook)
}