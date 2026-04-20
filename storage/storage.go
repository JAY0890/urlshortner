package storage


type Urls struct{

	urls map[string]string
}

func NewUrls() *Urls{
	return &Urls{
		urls: make(map[string]string),
	}
}

func (u *Urls) Add(key,val string){
	u.urls[key]=val
}

func (u *Urls) Exists(key string) bool{
	
	_,ok:=u.urls[key]

	return  ok
}

func (u *Urls) Get(key string) string{
	
	val:=u.urls[key]

	return  val
}

func (u *Urls) ValueExist(value string) (string, bool){


	for k,v:=range u.urls{
        
		if(value==v){
			return k,true
		}
	}

	return " ",false;

	
}