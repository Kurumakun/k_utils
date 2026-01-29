package main 

import (
	"fmt"
	"os/exec"
	"flag"
)
func main() {
	namespace := flag.String("namespace", "default", "namespace opisanie")
	pod := flag.String("pod", "", "pod in namespace")
	replicaset := flag.String("replicaset", "", "Replicaset name")
	flag.Parse()
	if *pod == "" {//это значит что если под не указан, то выходим!!
		fmt.Println("Error: --pod flag is required")
		return
	}
	fmt.Println("Checking pod:", *pod, "in namespace", *namespace)
	
	if *replicaset != "" {
		fmt.Println("\n === REPLICASET INFO === ")
		replicasetcmd := exec.Command("kubectl", "get", "replicaset", *replicaset, "-n", *namespace)
		replicasetoutput, err := replicasetcmd.Output()

		if err != nil {
			fmt.Println("Error getting replicaset:", err)
		} else {
			fmt.Println(string(replicasetoutput))
		}

		fmt.Println("\n === REPLICASET DESCRIBE ===")

		describeReplicasetcmd := exec.Command("kubectl", "describe", "replicaset", *replicaset, "-n", *namespace)
		describeReplicasetoutput, err := describeReplicasetcmd.Output()

		if err != nil {
			fmt.Println("Describing is faled!!!")
		}
		fmt.Println(string(describeReplicasetoutput))
	}


	cmd := exec.Command("kubectl", "get", "pod", *pod, "-n", *namespace)
	output, err := cmd.Output()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("\n=== POD INFO ===")
	fmt.Println(string(output))

	cmdDescribe := exec.Command("kubectl", "describe", "pod", *pod, "-n", *namespace)
	describeOutput, err := cmdDescribe.Output()
	if err != nil {
		fmt.Println("EBANAT")
		return
	}
	fmt.Println("\n === Describe POD ===")
	fmt.Println(string(describeOutput))

	cmdLogs := exec.Command("kubectl", "logs", *pod, "-n", *namespace, "--tail=20")

	logsOutput, err := cmdLogs.Output()
	if err != nil {
		fmt.Println("More Practice bitch")
		return
	}
	fmt.Println("\n === POD LOGS ===")
	fmt.Println(string(logsOutput))
}
