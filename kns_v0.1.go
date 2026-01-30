package main
import (
	"fmt"
	"os/exec"
)
func main() {
	fmt.Println("=== K8S NAMESPACE SWITCHER ===")
	
	namespacecmd := exec.Command("kubectl", "get", "namespaces", "-o", "name")

	namespaceoutput, err := namespacecmd.Output()
	if err != nil {
		fmt.Println("Error! Cant get namespace!!")
		return
	}
	fmt.Println(string(namespaceoutput))
}