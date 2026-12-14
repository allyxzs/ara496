# Changelog

## 1.0.0 — 2026-12-14

- Primeira versão do ARA 496 · Analista de Logs.
- Análise local de logs Apache/Nginx (combined/common), syslog BSD, JSON por
  linha e linhas genéricas com timestamp ISO, nível ou IP.
- Linha do tempo por minuto (ou por hora em janelas longas), detecção de
  picos com sensibilidade ajustável, erros/avisos, top IPs e caminhos,
  status, métodos, níveis e bytes servidos.
- Sala de escuta web em `127.0.0.1:4960`: osciloscópio de fósforo verde com
  a forma de onda do tráfego, barras de erro, VU da taxa de erro e botões
  giratórios de sensibilidade e varredura.
- CLI `demo` (determinística), `analise`, `grafico`, `serve` e `help`;
  API JSON com 200/400/404/405. Só biblioteca padrão do Go.
