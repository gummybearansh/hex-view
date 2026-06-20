package main 

import (
	"os"
	"fmt"
)

func main(){
	// making it into a cli - user will give u the file to operate on 
	if len(os.Args) != 2 {
		fmt.Println("Usage: hex-view <File_name>")
		return;
	}
	file_name := os.Args[1]


	file, err := os.Open(file_name)
	if err != nil {
		// will handle the file does not exist etc error as well
		fmt.Println(err)
		return;
		// fmt.Println(file) // nil
	}
	// defer = postpones the execution of this statement till the surrounding function returns - excellent to keep opening nad closing together
	defer file.Close()

	size := 16 // 16 byte for easy print formatting 
	store := make([]byte, size)


	// while loop -> pure for loop
	i := 0
	for {
		// read 16 byte
		count, err := file.Read(store)
		
		if count == 0 {
			fmt.Println("EOF")
			break
		} else if err != nil {
			fmt.Println(err)
		}
		 

		// first column - position of first byte - pad with 0s + minimum 8 digits
		// %x placeholder - prints base 16 hexadecimal
		fmt.Printf("%08x: ", i)
		// then we increment
		i += count


		// now need to print the hex 2 digits at a time 
		for it := 0; it < count; it += 2 {
			end := it + 2 
			// incase on last byte -> end > count
			end = min(end, count)

			// 2 byte chunk
			chunk := store[it:end]
			if len(chunk) == 1 { 
				// don't want it trailing with a space if __ follows
				fmt.Printf("%02x", chunk[0])
			} else { 
				fmt.Printf("%02x%02x ", chunk[0], chunk[1])
			}
		}

		if count < size {
			// if odd - then just pad with _ once to complete previous pair 
			if count % 2 == 1 {
				fmt.Print("__ ")
			}

			// rounded up count / 2 = 8 if they're all printed
			printed := (count + 1) / 2 
			missing := 8 - printed

			for range missing {
				fmt.Printf("____ ")
			}
		}

		// final column - print these 16 bytes as ascii if possible 
		fmt.Printf(" ")
		// only the first count bytes
		for _, byte := range store[:count] { 
			// ascii character range ' ' -> '~'
			if byte < 32 || byte > 126 {
				fmt.Printf(".")
			} else {
				fmt.Printf("%c", byte)
			}
		}
		fmt.Printf("\n")


		// prevent ghost data - if your buffer is 16 bytes - and u only had 4 bytes to read - the remaining 5 -> 16 bytes will be previous iteration's data -> slice it using the count wow
		// fmt.Printf("%x",store[:count])
		// i += 1
	}
}
