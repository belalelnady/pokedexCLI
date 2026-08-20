package main


func main(){

   conf := &config{
	   commands : getCommands(),
	   Next : "" ,
	   Previous : "", 
	}


   replMain(conf)
}
