package main 

import (
	"os"
	"fmt"
)

func main(){
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
		// fmt.Println(file) // nil
	}
	// defer = postpones the execution of this statement till the surrounding function returns - excellent to keep opening nad closing together
	defer file.Close()

	var size int
	fmt.Println("Size of buffer to read (bigger = faster)")
	// need to pass pointer to the variable u want to update - not the variable directly
	_, err = fmt.Scan(&size)
	store := make([]byte, size)
	fmt.Println(size)
	// 1 byte store
	// 1 byte = 8 bits, 1 hex = 4 bits -> 2 hex digits per byte


	// while loop -> pure for loop
	i := 0
	for {
		// read 1 byte
		count, err := file.Read(store)
		
		if count == 0 {
			fmt.Printf("\nFile read successfully, size of buffer: %d, iterations required: %d: ", size, i)
			
			break
		} else if err != nil {
			fmt.Println(err)
		}
		 

		// %x placeholder - prints base 16 hexadecimal
		// prevent ghost data - if your buffer is 16 bytes - and u only had 4 bytes to read - the remaining 5 -> 16 bytes will be previous iteration's data -> slice it using the count wow
		fmt.Printf("%x",store[:count])
		i += 1
	}
}
