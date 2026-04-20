package main

import (
	// "fmt"
	"net/http"
	"urlshortnert/storage"
	"urlshortnert/random_generator"
)




func main(){
	

	key,val:="opq89","https://www.google.com/"

	umap:=storage.NewUrls()

	umap.Add(key,val)


	http.HandleFunc("GET /redir/{val}",func(w http.ResponseWriter, r *http.Request) {
       		val:=r.PathValue("val")

			if umap.Exists(val){
				re:=umap.Get(val)

				http.Redirect(w,r,re,301)

			}
	})
	
	http.HandleFunc("GET /get",func(w http.ResponseWriter, r *http.Request) {

		val:=r.URL.Query().Get("url")
   	      
		k,b:=umap.ValueExist(val)

		if b{
			
			w.Write([]byte(k))
			return
		}else{

			key,value:=randomgenerator.GetRandom(),val

			umap.Add(key,value)

			w.Write([]byte(key))
		}




		
	})
	 

	http.ListenAndServe(":3000",nil)
	 
}

