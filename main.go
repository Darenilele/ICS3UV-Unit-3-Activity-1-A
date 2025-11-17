/**
 * @author Daren Ileleji
 * @versopn 1.0.0
 * @date 2025-11-17
 * @fileoverview This program will show declration of variable
 */

package main

import "fmt"

func main() {
	 // int data type = count
	var count int = 30

	 // int64  data type = big_number
	var big_number int64 = 99999999999999

	 // float32 data = type temperature
	var temperature float32 = 12.5

	// float64 data type = molecules
	var molecules float64 = 126472833.231

	// string data type = ICS3U
	var ICS3U string = "ICS3U"

	// boolean data type = play_again
	var play_again bool = true

	 // Display each data type on screen
	fmt.Println("Can you count up to", count, "?")
	fmt.Println("This is a really huge number", big_number, "!")
	fmt.Println("The outside temperature is currently", temperature)
	fmt.Println("A drop of water may contain", molecules, "molecules.")
	fmt.Println("Do you like", ICS3U, "?")
	fmt.Println("True or False; Computer Programming is cool:", play_again)

	fmt.Println("\nDone.")













}

