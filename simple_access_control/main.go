package main

import "fmt"

type Document struct {
	ID      int
	Owner   string
	Content string
}

func main() {
	documents := []Document{
		{ID: 1, Owner: "userA", Content: "UserA - Project notes"},
		{ID: 2, Owner: "userA", Content: "UserA - Personal todo list"},
		{ID: 3, Owner: "userA", Content: "UserA - Interview prep"},
	
		{ID: 4, Owner: "userB", Content: "UserB - Expense tracker"},
		{ID: 5, Owner: "userB", Content: "UserB - Internship tasks"},
	
		{ID: 6, Owner: "userC", Content: "UserC - Research draft"},
		{ID: 7, Owner: "userC", Content: "UserC - API design notes"},
		{ID: 8, Owner: "userC", Content: "UserC - Bug list"},
	
		{ID: 9, Owner: "admin1", Content: "Admin - System configuration"},
		{ID: 10, Owner: "admin1", Content: "Admin - Audit report"},
	}
	

	var username, role string
	var docID int

	fmt.Print("Enter username: ")
	fmt.Scanln(&username)

	fmt.Print("Enter role (user/admin): ")
	fmt.Scanln(&role)

	fmt.Print("Enter document ID to access: ")
	fmt.Scanln(&docID)

	var requestedDoc *Document

	for i := range documents {
		if documents[i].ID == docID {
			requestedDoc = &documents[i]
			break
		}
	}

	if requestedDoc == nil {
		fmt.Println("Document not found")
		return
	}

	if role == "admin" {
		fmt.Println("Access Granted (Admin)")
		fmt.Println("Content:", requestedDoc.Content)
	} else if requestedDoc.Owner == username {
		fmt.Println("Access Granted")
		fmt.Println("Content:", requestedDoc.Content)
	} else {
		fmt.Println("Access Denied")
	}
}
