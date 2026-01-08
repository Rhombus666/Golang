package main
import ("fmt")

func main() {
  var Something string

  fmt.Print("Type Something: ")
  fmt.Scan(&Something)
  fmt.Println(Something)
}