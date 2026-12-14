package main

import (
	"fmt"
	"strings"
	"time"
)

// LogDemo é um log sintético 100% determinístico (timestamps fixos, sem
// relógio, sem aleatoriedade): 60 minutos de tráfego Apache/Nginx com um
// pico às 09:37, mais linhas syslog e JSON na mesma janela. Roda igual
// dentro de qualquer clone, em qualquer máquina.
func LogDemo() string {
	ips := []string{"192.168.0.14", "192.168.0.22", "10.0.0.7", "172.16.0.31",
		"192.168.0.14", "203.0.113.9", "10.0.0.7", "198.51.100.4"}
	caminhos := []string{"/", "/produtos", "/api/pedidos", "/login", "/static/app.css",
		"/api/pedidos", "/blog/como-ouvir-logs", "/favicon.ico"}
	metodos := []string{"GET", "GET", "GET", "POST", "GET"}
	base := time.Date(2026, 12, 14, 9, 0, 0, 0, time.FixedZone("-03", -3*3600))
	var b strings.Builder
	contador := 0
	for minuto := 0; minuto < 60; minuto++ {
		n := 6 + (minuto*7)%9
		if minuto == 37 {
			n += 38
		}
		if minuto == 38 {
			n += 22
		}
		if minuto == 39 {
			n += 9
		}
		for i := 0; i < n; i++ {
			contador++
			t := base.Add(time.Duration(minuto)*time.Minute + time.Duration((i*13)%60)*time.Second)
			status := 200
			switch {
			case minuto >= 37 && minuto <= 39 && i%3 == 0:
				status = 502
			case contador%17 == 0:
				status = 404
			case contador%29 == 0:
				status = 500
			case contador%11 == 0:
				status = 301
			}
			bytes := 420 + (contador*137)%5200
			fmt.Fprintf(&b, "%s - - [%s] \"%s %s HTTP/1.1\" %d %d \"-\" \"Mozilla/5.0\"\n",
				ips[contador%len(ips)], t.Format("02/Jan/2006:15:04:05 -0700"),
				metodos[contador%len(metodos)], caminhos[contador%len(caminhos)], status, bytes)
		}
	}
	// Syslog na mesma janela (ano omitido pelo formato, como no mundo real)
	syslog := []struct {
		minuto int
		msg    string
	}{
		{3, "sshd[812]: Accepted password for thiago from 192.168.0.14 port 51122"},
		{12, "cron[441]: (root) CMD /usr/local/bin/backup.sh"},
		{21, "kernel: WARNING: CPU temperature above threshold"},
		{37, "nginx[990]: upstream timed out while connecting to 10.0.0.7"},
		{37, "app[1204]: ERROR: fila de pedidos cheia, descartando evento"},
		{38, "app[1204]: ERROR: falha ao gravar no banco, tentando de novo"},
		{40, "systemd[1]: Started nightly-cleanup.service"},
		{52, "sshd[812]: Failed password for invalid user admin from 203.0.113.9"},
	}
	for _, s := range syslog {
		t := base.Add(time.Duration(s.minuto) * time.Minute)
		fmt.Fprintf(&b, "%s %s servidor %s\n", t.Format("Jan"), t.Format("_2 15:04:05"), s.msg)
	}
	// JSON por linha
	for i := 0; i < 10; i++ {
		t := base.Add(time.Duration(5+i*6) * time.Minute)
		nivel, msg := "info", "pedido processado"
		if i == 6 {
			nivel, msg = "error", "timeout no gateway de pagamento"
		}
		fmt.Fprintf(&b, "{\"time\":%q,\"level\":%q,\"msg\":%q,\"ip\":\"10.0.0.7\",\"path\":\"/api/pedidos\",\"status\":%d,\"bytes\":%d}\n",
			t.Format(time.RFC3339), nivel, msg, map[bool]int{true: 504, false: 200}[i == 6], 300+i*41)
	}
	b.WriteString("linha solta sem formato reconhecível\n")
	return b.String()
}

// RelatorioDemo analisa o log embutido com a sensibilidade padrão.
func RelatorioDemo() Relatorio {
	return Analisar(LogDemo(), 2)
}
