package main

import (
	"html/template"
	"net/http"
	"os"
	"strconv"
)

var exps []experiment

type experiment struct {
	ID string
	Lib string
	Date string
	Gpu string
	Desc string
	Gpucomm string
	Libcomm string
	Sim string
	Res string
	RepLink string
}

type test struct {
	S1 string
	S2 string
}

func numexp(s string) int {
	c := 0
	for i := 0; i < len(s); i++ {
		if (string(s[i]) >= "0" && string(s[i]) <= "9") {
			c1, _ := strconv.Atoi(string(s[i]))
			c = (c*10 + c1)
		}
	}
	return c
}

func h2(w http.ResponseWriter, r *http.Request) {
	s := r.URL.String()
	anonstr := struct {
		U string
		Inf experiment
	} {
		U: s,
		Inf: exps[numexp(s)],
	}
	d := template.Must(template.New("main").Parse(`<div>
		<hr>
		<h1>INFO</h1>
		<p>{{ .U}}</p>
		<p>{{ .Inf.ID}}</p>
		<hr>
	</div>`))
	d.Execute(w, anonstr)
}

func h() {
	d := template.Must(template.New("main").Parse(`<head>
			<style>
				th, td {
				border: 1px solid #111111}
			</style>
		</head>
		<div>
		<h1>SparceLinearAlgebra - Vortex</h1>
		<p>description</p>
		<hr>
		<p>our experiments:</p>
		<table id="Tab">
		<thead>
		<tr>
			<th>ID</th>
			<th>library</th>
			<th>date</th><th>Risc-V GPU type</th>
			<th>description</th><th>GPU commit</th>
			<th>Library commit</th>
			<th>Simulator</th>
			<th>Result</th>
			<th>Link to repository</th>
			<th>Info</th>
		</tr>
		</thead>
		<tbody>
			{{range .}}
			<tr>
				<td> {{ .ID}} </td>
				<td> {{ .Lib}} </td>
				<td> {{ .Date}} </td>
				<td> {{ .Gpu}} </td>
				<td> {{ .Desc}} </td>
				<td> {{ .Gpucomm}} </td>
				<td> {{ .Libcomm}} </td>
				<td> {{ .Sim}} </td>
				<td> {{ .Res}} </td>
				<td> {{ .RepLink}} </td>
				<td><a href="/exp{{ .ID}}"> info </a></td>
			</tr>
			{{end}}
		</tbody>
		</table>
		<a href="/info">info</a>
</div>`))
	f, _ := os.Create("main.html")
	d.Execute(f, exps)
}

func main() {
	serv := http.NewServeMux()
	exps = append(exps, experiment{ID: "0", Lib: "iostream", Date: "27.11.2026", Gpu: "Nvidia GeForce RTX 5090", Desc: "test", Gpucomm: "111", Libcomm: "222", Sim: "testsim", Res: "Good", RepLink: "https://github.com"})
	exps = append(exps, experiment{ID: "1", Lib: "iostream1", Date: "27.11.2026", Gpu: "Nvidia GeForce RTX 5090", Desc: "test", Gpucomm: "111", Libcomm: "222", Sim: "testsim", Res: "Good", RepLink: "https://github.com"})
	exps = append(exps, experiment{ID: "2", Lib: "iostream2", Date: "27.11.2026", Gpu: "Nvidia GeForce RTX 5090", Desc: "test", Gpucomm: "111", Libcomm: "222", Sim: "testsim", Res: "Good", RepLink: "https://github.com"})
	exps = append(exps, experiment{ID: "3", Lib: "iostream", Date: "27.11.2026", Gpu: "Nvidia GeForce RTX 5090", Desc: "test", Gpucomm: "111", Libcomm: "222", Sim: "testsim", Res: "Good", RepLink: "https://github.com"})
	exps = append(exps, experiment{ID: "4", Lib: "iostream1", Date: "27.11.2026", Gpu: "Nvidia GeForce RTX 5090", Desc: "test", Gpucomm: "111", Libcomm: "222", Sim: "testsim", Res: "Good", RepLink: "https://github.com"})
	exps = append(exps, experiment{ID: "5", Lib: "iostream2", Date: "27.11.2026", Gpu: "Nvidia GeForce RTX 5090", Desc: "test", Gpucomm: "111", Libcomm: "222", Sim: "testsim", Res: "Good", RepLink: "https://github.com"})
	exps = append(exps, experiment{ID: "6", Lib: "iostream", Date: "27.11.2026", Gpu: "Nvidia GeForce RTX 5090", Desc: "test", Gpucomm: "111", Libcomm: "222", Sim: "testsim", Res: "Good", RepLink: "https://github.com"})
	exps = append(exps, experiment{ID: "7", Lib: "iostream1", Date: "27.11.2026", Gpu: "Nvidia GeForce RTX 5090", Desc: "test", Gpucomm: "111", Libcomm: "222", Sim: "testsim", Res: "Good", RepLink: "https://github.com"})
	exps = append(exps, experiment{ID: "8", Lib: "iostream2", Date: "27.11.2026", Gpu: "Nvidia GeForce RTX 5090", Desc: "test", Gpucomm: "111", Libcomm: "222", Sim: "testsim", Res: "Good", RepLink: "https://github.com"})
	exps = append(exps, experiment{ID: "9", Lib: "iostream", Date: "27.11.2026", Gpu: "Nvidia GeForce RTX 5090", Desc: "test", Gpucomm: "111", Libcomm: "222", Sim: "testsim", Res: "Good", RepLink: "https://github.com"})
	exps = append(exps, experiment{ID: "10", Lib: "iostream1", Date: "27.11.2026", Gpu: "Nvidia GeForce RTX 5090", Desc: "test", Gpucomm: "111", Libcomm: "222", Sim: "testsim", Res: "Good", RepLink: "https://github.com"})
	exps = append(exps, experiment{ID: "11", Lib: "iostream2", Date: "27.11.2026", Gpu: "Nvidia GeForce RTX 5090", Desc: "test", Gpucomm: "111", Libcomm: "222", Sim: "testsim", Res: "Good", RepLink: "https://github.com"})
	for i:= 0; i < len(exps); i++ {
		serv.HandleFunc("/exp" + exps[i].ID, h2)
	}
	h()
}
