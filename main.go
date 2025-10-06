package main

import (
	"fmt"
	"strings"
)

func main() {
	// var conferenceName string = "Go Conference"
	conferenceName := "Go Conference"
	/*
		var conferenceName string = "Go Conference" is same as var conferenceName = "Go Conference" and  conferenceName := "Go Conference"
		this := is called short assignment operator and we can not use it to assign constants
	*/

	//constant variable
	const conferenceTickets = 50

	var remainingTickets uint = 50
	// fmt.Println("!!! Welcome to our,", conferenceName, "booking application...")
	// fmt.Println("We have total of", conferenceTickets, "and we have", remainingTickets, "still available")
	fmt.Printf("!!! Welcome to our %v booking application...\n", conferenceName)
	fmt.Printf("We have total of %v tickets and we have %v still available\n", conferenceTickets, remainingTickets)

	// var bookings [50]string
	/*
		var bookings = [50]string{} array with all empty initial values
		bookings[0] = userName + " Kumar"
	*/

	var bookingsSlice []string

	/*
		var  bookingsSlice []string is slice which is similar to dynamic array in java i.e array list
		bookingsSlice = append(bookingsSlice, userName+" Kumar") append function is used to add new element to slice
		alternate syntax to declare slice is bookingsSlice := []string{}
	*/

	for {

		var userName string
		var ticketRequested uint

		fmt.Printf("Enter your name\n")
		fmt.Scan(&userName)
		fmt.Printf("Enter qty of ticket\n")
		fmt.Scan(&ticketRequested)
		//ask user name
		if ticketRequested > remainingTickets {
			fmt.Printf("We only have %v tickets remaining, so you can't book %v tickets\n", remainingTickets, ticketRequested)
			continue
		}
		remainingTickets -= ticketRequested
		bookingsSlice = append(bookingsSlice, userName+" Kumar")
		firstNames := []string{}
		for _, bookingDetail := range bookingsSlice {
			/*
				_ is used to ignore the index value of the slice
				range is used to iterate over the slice or array
				bookingDetail is used to get the value of the slice or array like for each loop in java
			*/
			var names = strings.Fields(bookingDetail)
			firstNames = append(firstNames, names[0])
		}
		// fmt.Println(bookingsSlice)
		// fmt.Println(len(bookingsSlice))
		fmt.Printf("Thank you %v for booking %v tickets. You will receive a confirmation email\n", userName, ticketRequested)
		fmt.Printf("Total %v tickets are remaining", remainingTickets)
		fmt.Println(firstNames)

		var isTicketAvailable bool = remainingTickets == 0
		if isTicketAvailable {
			fmt.Println("!!! Our conference is booked out. Come back next year")
			break
		}
	}

}
