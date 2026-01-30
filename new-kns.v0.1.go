package main
import (
	"fmt"
	"bufio"
	"os"
	"strings"
)
func main() {

	scanner := byfio.Scanner(os.Stdin) //переменная scanner хранит в себе созданную "читалку" 
	fmt.Println("Enter namespace")
	scanner.Scan //прочитал и сохранил внутри переменной scanner
	text := scanner.Text() // достал сохраненное из scanner переменной

}