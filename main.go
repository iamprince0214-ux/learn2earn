package main

import (
	"fmt"
	"strings"
)

func main() {

	var conferenceName ="Go conference  "
	const conferenceTickets = 50
	var remainingTickets uint = 50
	bookings:= []string{}
	



	fmt.Printf("Welcome to %v booking application\n", conferenceName) 
    fmt.Printf("We have total of %v tickets and % v are still available\n",conferenceTickets, remainingTickets, )
	fmt.Println(" Get your tickets here to attend")

	for{
		var FirstName string
	    var LastName string
	    var Email string
	    var UserTickets uint

	    fmt.Println("Enter Your First Name")
	    fmt.Scan(&FirstName)

	
	    fmt.Println("Enter Your Last Name")
	    fmt.Scan(&LastName)

	    fmt.Println("Enter Your Email")
	    fmt.Scan(&Email)


	    fmt.Println("How many Tickets do you need")
	    fmt.Scan(&UserTickets)

		if UserTickets <= remainingTickets{
			 remainingTickets= remainingTickets-UserTickets
	         bookings = append(bookings ,FirstName + " " + LastName)



	         fmt.Printf("Thank you %v %v for booking %v tickets, you will recieve a confirmation email at %v \n",FirstName,LastName,UserTickets,Email)
             fmt.Printf("%v tickets remaining for %v\n",remainingTickets,conferenceName )

             firstNames:=[]string{}
		     for _, booking:=range bookings{
			     var names = strings.Fields(booking)
		    	firstNames = append(firstNames, names[0])
	    	}

	         fmt.Printf("These are all the bookings %v\n",firstNames,)
		     if remainingTickets==0{
		        	fmt.Println("our conference is booked out, come back next year")
			         break

		    }
		}else{
			fmt.Printf("we only have %v tickets remaining, so you cant book %v tickets\n",remainingTickets,UserTickets)
		}


	}


	



}
