package main

import (
	"fmt"
	"strings"
)

const conferenceName = "Go Conference 2026"
const totalTickets uint = 50

var remainingTickets uint = 50
var bookings = make([]UserData, 0)

type UserData struct {
	firstName       string
	lastName        string
	email           string
	numberOfTickets uint
}

func main() {
	greetUsers()

	for remainingTickets > 0 {
		firstName, lastName, email, userTickets := getUserInput()

		isValidName := len(firstName) >= 2 && len(lastName) >= 2
		isValidEmail := strings.Contains(email, "@")
		isValidTicketNumber := userTickets > 0 && userTickets <= remainingTickets

		if isValidName && isValidEmail && isValidTicketNumber {
			bookTicket(firstName, lastName, email, userTickets)
			printFirstNames()

			if remainingTickets == 0 {
				fmt.Println("🎉 All tickets are sold out! See you at the conference.")
				break
			}
		} else {
			if !isValidName {
				fmt.Println("❌ First or last name is too short.")
			}
			if !isValidEmail {
				fmt.Println("❌ Invalid email address.")
			}
			if !isValidTicketNumber {
				fmt.Println("❌ Invalid number of tickets.")
			}
		}
	}
}

func greetUsers() {
	fmt.Printf("Welcome to %v booking application!\n", conferenceName)
	fmt.Printf("We have %v total tickets and %v are still available.\n", totalTickets, remainingTickets)
	fmt.Println("Get your tickets here to attend.")
}

func getUserInput() (string, string, string, uint) {
	var firstName string
	var lastName string
	var email string
	var userTickets uint

	fmt.Print("Enter your first name: ")
	fmt.Scan(&firstName)

	fmt.Print("Enter your last name: ")
	fmt.Scan(&lastName)

	fmt.Print("Enter your email address: ")
	fmt.Scan(&email)

	fmt.Print("Enter number of tickets: ")
	fmt.Scan(&userTickets)

	return firstName, lastName, email, userTickets
}

func bookTicket(firstName string, lastName string, email string, userTickets uint) {
	remainingTickets -= userTickets

	userData := UserData{
		firstName:       firstName,
		lastName:        lastName,
		email:           email,
		numberOfTickets: userTickets,
	}

	bookings = append(bookings, userData)

	fmt.Printf("\n✅ Thank you %v %v for booking %v tickets.\n", firstName, lastName, userTickets)
	fmt.Printf("📩 Confirmation will be sent to %v\n", email)
	fmt.Printf("🎟 %v tickets remaining for %v\n\n", remainingTickets, conferenceName)
}

func printFirstNames() {
	firstNames := make([]string, 0)
	for _, booking := range bookings {
		firstNames = append(firstNames, booking.firstName)
	}
	fmt.Printf("Current bookings: %v\n\n", firstNames)
}
