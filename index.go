package main //points to the directory you're in

import (
	"fmt"
	"strconv"
	"week4-task/helpers"
) //

func main() { //the starting point to the application
	fmt.Print("Hi, welcome to Nathan's university\n")
	fmt.Print("Please type your grade: ")

	var userGrade string
	_, _ = fmt.Scan(&userGrade)

	value, err := strconv.ParseFloat(userGrade, 32)
	if err != nil {
		fmt.Println("Fatal Error occurred: Grade parsing failed")
	}

	var grade string = helpers.GradeCalculator(value)
	fmt.Println("Your grade is:", grade)

}
