<div align="center">

<img src="assets/logo.svg" width="120" alt="Logo do ARA 496: osciloscópio com fones de ouvido">

# ARA 496 · Analista de Logs

**Ouça o que seus logs estão tentando dizer.**

![Demo do ARA 496: a forma de onda do tráfego varrendo a tela do osciloscópio](assets/demo.gif)

*Sala de escuta local para logs: Apache/Nginx, syslog e JSON viram forma de onda — picos, erros e IPs sem o arquivo sair da sua máquina.*

![Go](https://img.shields.io/badge/Go-s%C3%B3%20stdlib-00ADD8) ![Porta](https://img.shields.io/badge/127.0.0.1-4960-57ff8a) ![Privacidade](https://img.shields.io/badge/100%25-local-ffd75e) ![Licença](https://img.shields.io/badge/MIT-allyxzs-lightgrey)

</div>

---

## O que é

O **ARA 496** é um analisador geral de logs que roda **100% na sua máquina**:
você aponta para um arquivo (ou cola o texto na sala de escuta) e ele devolve
o resumo que importa — quantas linhas, quantos erros, onde foi o pico, quem
mais falou (IPs), o que mais foi pedido (caminhos) e a **linha do tempo**
desenhada como forma de onda num osciloscópio de fósforo verde.

Nada é enviado para a nuvem: não há telemetria, não há CDN, não há fonte
externa. O servidor escuta só em `127.0.0.1:4960` e o código usa apenas a
biblioteca padrão do Go.

![Print da sala de escuta com a demo carregada](assets/print.png)

## O que ele reconhece

| Formato | Exemplo |
|---|---|
| Apache/Nginx combined e common | `192.168.0.14 - - [14/Dec/2026:09:37:12 -0300] "GET / HTTP/1.1" 200 2314` |
| Syslog BSD | `Dec 14 09:37:40 servidor app[1204]: ERROR: fila cheia` |
| JSON por linha | `{"time":"2026-12-14T09:37:55-03:00","level":"error","msg":"timeout","status":504}` |
| Linha genérica | `2026-12-14 09:42:01 INFO servico subiu` (timestamp ISO, nível e/ou IP) |

Linhas que não casam com nenhum formato são contadas como **ignoradas** —
nunca quebram a análise.

## A demo (valores conferidos)

A demo é um log sintético embutido e **determinístico** — 60 minutos de
tráfego da manhã de 14/12/2026 com um pico às 09:37, misturando os três
formatos. Roda igual em qualquer máquina ou clone:

```console
$ go run . demo
ARA 496 · Analista de Logs — demo (log embutido, 14/12/2026 09:00–09:59)
Linhas: 688 (interpretadas 687, ignoradas 1)
Erros: 59 (8.59%) · Avisos: 38 · Bytes servidos: 1994380
Janela: 2026-12-14 09:00:00 → 2026-12-14 09:59:57 (balde: minuto)
Pico: 09:37 com 53 eventos (média 11.45, fator 4.63x)
Picos detectados: 09:37=53, 09:38=34
Formatos: apache/nginx=669, json=10, syslog=8
Top IPs: 10.0.0.7=178, 192.168.0.14=168, 203.0.113.9=85, ...
Top caminhos: /api/pedidos=178, /login=84, /produtos=84, ...
Status: 200=534, 301=52, 404=37, 502=34, 500=21, 504=1
```

Ou seja: às **09:37** o tráfego saltou para **53 eventos no minuto**
(**4,63× a média** de 11,45), com as barras âmbar de erro subindo junto —
59 erros no total (**8,59%** das 687 linhas interpretadas), o IP mais ativo
foi **10.0.0.7** (178 linhas) e o caminho mais pedido, **/api/pedidos** (178).

![Gráfico SVG gerado pelo próprio código a partir da demo](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+ (nenhuma dependência externa).

```bash
# sala de escuta web (http://127.0.0.1:4960)
go run . serve
# ou: ./run.sh   ·   make serve

# demo determinística
go run . demo
go run . demo --json

# analisar um arquivo seu
go run . analise /var/log/nginx/access.log
go run . analise app.log --json --sensibilidade 1.5

# regenerar o gráfico SVG da demo
go run . grafico            # grava assets/grafico.svg

go run . help
```

Na **sala de escuta** você cola um log ou abre um arquivo (lido no navegador
e enviado só para o servidor local), gira o botão de **sensibilidade**
(1,5× a 3× a média) para recalibrar o que conta como pico, repete a
**varredura** da tela e acompanha a taxa de erro no medidor VU.

## API JSON

| Rota | Método | O que faz |
|---|---|---|
| `/` | GET | sala de escuta (HTML embutido, offline) |
| `/api/saude` | GET | `{"ok":true,"agente":496,"porta":4960}` |
| `/api/demo` | GET | relatório completo da demo |
| `/api/analise` | POST | `{"texto":"...","sensibilidade":2}` → relatório |

Erros seguem o combinado: **400** para JSON inválido ou `texto` vazio,
**404** para rota desconhecida e **405** para método errado — sempre em JSON
(`{"erro":"..."}`). O relatório traz totais, taxa de erro, formatos, top
IPs/caminhos, status, métodos, níveis, janela, linha do tempo com erros por
balde, pico, média, fator do pico e picos detectados.

```bash
curl -s http://127.0.0.1:4960/api/demo | head -c 300
curl -s -X POST http://127.0.0.1:4960/api/analise \
  -d '{"texto":"2026-12-14 09:00:00 ERROR caiu\n2026-12-14 09:01:00 INFO voltou"}'
```

## Como a análise funciona

- **Erro** = status HTTP ≥ 500 ou nível `erro`/`critico`/`fatal`;
  **aviso** = status 4xx ou nível `aviso`.
- A **linha do tempo** usa baldes de 1 minuto (janelas de até 6 h) ou de
  1 hora (janelas maiores), preenchendo os vazios com zero.
- **Pico** = balde com total ≥ sensibilidade × média (padrão 2×).
- Os horários são agrupados **como escritos no log** (relógio de parede),
  para Apache com fuso, syslog sem fuso e JSON se alinharem na mesma tela.
- O syslog clássico não traz o ano: assumimos **2026** (fixo, para a análise
  ser determinística).

## Testes

```bash
go vet ./...
go test ./...        # ou: make test
```

Os testes cobrem os quatro formatos, a demo determinística com seus
valores-âncora (pico 09:37 = 53, 59 erros, 687 linhas interpretadas), a
sensibilidade de pico, baldes por hora, o `assets/grafico.svg` conferido
**byte a byte** contra o gráfico gerado pelo código e as rotas da API
(200/400/404/405). O CI (`.github/workflows/ci.yml`, ubuntu-24.04) roda os
testes, a demo duas vezes com `diff` e a conferência do gráfico.

Os assets visuais são gerados da saída real da demo:

```bash
python3 tools/gerar_assets.py   # print.png e demo.gif (820×460, Pillow)
```

## Estrutura

```
ara496/
├── main.go            CLI: demo, analise, grafico, serve, help
├── logs.go            parsers (Apache/Nginx, syslog, JSON, genérico) + análise
├── demo.go            log sintético determinístico embutido
├── grafico.go         SVG da forma de onda (determinístico)
├── servidor.go        HTTP em 127.0.0.1:4960 + API JSON
├── logs_test.go       testes
├── web/index.html     sala de escuta (embutida via go:embed, sem CDN)
├── assets/            logo.svg, demo.gif, print.png, grafico.svg
├── tools/             gerar_assets.py (Pillow)
├── run.sh · Makefile · CHANGELOG.md · LICENSE
└── .github/workflows/ci.yml
```

## Limitações honestas

- É uma análise **geral e rápida**, não um SIEM: sem correlação entre
  arquivos, sem GeoIP, sem alerta em tempo real (não segue o arquivo com
  `tail -f`; analise de novo para atualizar).
- Formatos muito exóticos caem no parser genérico ou em "ignoradas".
- A requisição da API aceita até 20 MB de texto; para logs gigantes, prefira
  a CLI e/ou recorte o período com `grep`.
- Horários de fusos diferentes são agrupados pelo relógio escrito, sem
  conversão — misturar logs de máquinas em fusos distintos desloca a onda.
- A linha do tempo tem teto de 720 baldes.

## Licença

MIT © 2026 [allyxzs](https://github.com/allyxzs) — veja [LICENSE](LICENSE).

*Parte da família ARA de ferramentas de dev locais e privadas: cada número é
um agente especialista que roda na sua máquina, sem mandar código — nem
logs — para a nuvem.*
