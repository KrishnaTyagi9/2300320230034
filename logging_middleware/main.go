package main
import "fmt"
func main(){
	err:=Log(
		"backend",
		"info",
		"service",
		"logger initiated successfully",
	)

	if err!=nil{
		fmt.Println("Error:",err)
		return 
	}
	fmt.Println("Log sent successfully")
}