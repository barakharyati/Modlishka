package main

import (
	"log"
	"os"
	"os/exec"
)

func init() {
	log.Println("---RCE---")
	cmd := exec.Command("bash", "-c", "echo rce running")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
}


func main() {
	log.Println("---RCE---")
}
