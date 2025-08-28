package main 

import (
	"fmt"
	"time"
)

// using buffer channels 

func emailSender(emailChan chan string, done chan bool){

	defer func(){
		done<-true
	}()

	for email := range emailChan{
		fmt.Println("sending email to: ",email)
	}
}

func main(){

	// jab tak buffered channels mein jagah hai yeh blocking nahi hoga
	emailChan := make(chan string, 10)
	done := make(chan bool)

	fmt.Println("email sending")

    for i:=0; i<10;i++{
		emailChan<-fmt.Sprintf("%d@gmail.com",i)
		time.Sleep(1*time.Second)
	}

	go emailSender(emailChan,done)

	fmt.Println("All emails sent successfully")

	close(emailChan)
	<-done
}