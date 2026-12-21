package main
import("encoding/json";"net/http";"errors")
func(a *app) installUART(m *http.ServeMux,p string){
	m.HandleFunc("GET "+p+"/uart/ports",func(w http.ResponseWriter,r *http.Request){
		v,e:=listSerialPorts();if e!=nil{problem(w,e);return};respond(w,v)
	})
	m.HandleFunc("GET "+p+"/uart/status",func(w http.ResponseWriter,r *http.Request){respond(w,a.uart.snapshot())})
	m.HandleFunc("POST "+p+"/uart/connect",func(w http.ResponseWriter,r *http.Request){
		var v struct{Port string};if e:=json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&v);e!=nil{problem(w,e);return}
		if e:=a.uart.connect(v.Port);e!=nil{problem(w,e);return};respond(w,a.uart.snapshot())
	})
	m.HandleFunc("POST "+p+"/uart/disconnect",func(w http.ResponseWriter,r *http.Request){a.uart.disconnect();respond(w,a.uart.snapshot())})
	m.HandleFunc("POST "+p+"/uart/send",func(w http.ResponseWriter,r *http.Request){
		var v struct{Text string;Enter bool};if e:=json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&v);e!=nil{problem(w,e);return}
		if e:=a.uart.manual(v.Text,v.Enter);e!=nil{problem(w,e);return};respond(w,a.uart.snapshot())
	})
	m.HandleFunc("GET "+p+"/uart/plan",func(w http.ResponseWriter,r *http.Request){
		a.mu.Lock();v,e:=a.ramPlanLocked();a.mu.Unlock();if e!=nil{problem(w,e);return};respond(w,v)
	})
	m.HandleFunc("POST "+p+"/uart/reset",func(w http.ResponseWriter,r *http.Request){a.uart.reset();respond(w,a.uart.snapshot())})
	m.HandleFunc("POST "+p+"/uart/step",func(w http.ResponseWriter,r *http.Request){
		var v struct{Step int;SHA string;Confirmed bool};if e:=json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&v);e!=nil{problem(w,e);return}
		if !v.Confirmed{problem(w,errors.New("Potwierdź gotowy prompt U-Boot"));return}
		a.mu.Lock();plan,e:=a.ramPlanLocked();if e==nil{e=a.uart.step(plan,v.Step,v.SHA,v.Confirmed)};a.mu.Unlock()
		if e!=nil{problem(w,e);return};respond(w,a.uart.snapshot())
	})
}
