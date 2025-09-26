package main

import (
	"booking-app/helper"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

var db *sql.DB

func initDB() {
	var err error
	connStr := "postgres://admin:secret@localhost:5433/bookingdb?sslmode=disable"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS bookings (
        id SERIAL PRIMARY KEY,
        first_name TEXT,
        last_name TEXT,
        email TEXT,
        tickets INT
    )`)
	if err != nil {
		panic(err)
	}

}

var conferenceName = "Go Conference"

const conferenceTickets = 50

var remainingTickets uint = 50
var bookings = make([]UserData, 0)

type UserData struct {
	firstName       string
	lastName        string
	email           string
	numberOfTickets uint
}

func main() {
	initDB()
	greetUsers()

	for {

		firstName, lastName, email, userTickets := getUserInput()
		isValidName, isValidEmail, isValidTicketNumber := helper.ValidateUserInput(firstName, lastName, email, userTickets, remainingTickets)

		if isValidName && isValidEmail && isValidTicketNumber {

			bookTicket(userTickets, firstName, lastName, email)
			go sendTicket(userTickets, firstName, lastName, email)

			firstNames := getFirstNames()
			fmt.Printf("The first names of bookings are: %v\n", firstNames)

			if remainingTickets == 0 {
				fmt.Println("Our conference is booked out. Come back next year.")
				break
			}

		} else {
			if !isValidName {
				fmt.Println("First name or last name you entered is too short")
			}
			if !isValidEmail {
				fmt.Println("The email address you entered does not contain an @ sign")
			}
			if !isValidTicketNumber {
				fmt.Println("The number of tickets you entered is invalid.")
			}

		}

	}

}

func greetUsers() {
	fmt.Printf("Welcome to %v booking application\n", conferenceName)
	fmt.Printf("We have a total of %v tickets and %v are still available\n", conferenceTickets, remainingTickets)
	fmt.Println("Get your tickets here to attend")
}

func getFirstNames() []string {
	rows, err := db.Query("SELECT first_name FROM bookings")
	if err != nil {
		fmt.Println("Error reading bookings:", err)
		return []string{}
	}
	defer rows.Close()

	firstNames := []string{}
	for rows.Next() {
		var firstName string
		rows.Scan(&firstName)
		firstNames = append(firstNames, firstName)
	}
	// for _, booking := range bookings {
	// 	firstNames = append(firstNames, booking.firstName)

	// }
	return firstNames
}

func getUserInput() (string, string, string, uint) {
	var firstName string
	var lastName string
	var email string
	var userTickets uint

	fmt.Println("Enter your first name:  ")
	fmt.Scan(&firstName)

	fmt.Println("Enter your last name:  ")
	fmt.Scan(&lastName)

	fmt.Println("Enter your email address:  ")
	fmt.Scan(&email)

	fmt.Println("Enter number of tickets:  ")
	fmt.Scan(&userTickets)

	return firstName, lastName, email, userTickets
}

func bookTicket(userTickets uint, firstName string, lastName string, email string) {
	remainingTickets = remainingTickets - userTickets

	// create map for a user
	// var userData = UserData{
	// 	firstName:       firstName,
	// 	lastName:        lastName,
	// 	email:           email,
	// 	numberOfTickets: userTickets,
	// }

	_, err := db.Exec("INSERT INTO bookings (first_name, last_name, email, tickets) VALUES ($1, $2, $3, $4)",
		firstName, lastName, email, userTickets)
	if err != nil {
		fmt.Println("Error saving booking:", err)
		return
	}

	// bookings = append(bookings, userData)
	fmt.Printf("List of bookings is %v\n", bookings)

	fmt.Printf("Thank you %v %v for booking %v tickets. You will receive a confirmation email at %v.\n", firstName, lastName, userTickets, email)
	fmt.Printf("%v tickets remaining for %v.\n", remainingTickets, conferenceName)
}

func sendTicket(userTickets uint, firstName string, lastName string, email string) {
	time.Sleep(10 * time.Second)
	var ticket = fmt.Sprintf("%v tickets for %v %v", userTickets, firstName, lastName)
	fmt.Println("####################")
	fmt.Printf("Sending ticket:\n %v to email address %v\n", ticket, email)
	fmt.Println("####################")
}
