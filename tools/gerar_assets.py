#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída REAL
da demo (`go run . demo --json`): a forma de onda é a linha do tempo que o
próprio agente calculou, com o pico e as barras de erro nos lugares certos.
Uso: python3 tools/gerar_assets.py   (requer Pillow e Go no PATH)
"""
import json
import math
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FONTE = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
FONTE_NEGRITO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"


def fonte(tamanho, negrito=False):
    try:
        return ImageFont.truetype(FONTE_NEGRITO if negrito else FONTE, tamanho)
    except OSError:
        return ImageFont.load_default()


def relatorio_demo():
    saida = subprocess.run(["go", "run", ".", "demo", "--json"], cwd=RAIZ,
                           capture_output=True, text=True, check=True)
    return json.loads(saida.stdout)


def desenhar(r, progresso=1.0):
    img = Image.new("RGB", (L, A), (20, 24, 18))
    d = ImageDraw.Draw(img, "RGBA")
    # parede com painéis acústicos
    for x in range(0, L, 118):
        d.line([(x, 0), (x, A)], fill=(26, 31, 24), width=2)
    # placa
    d.rounded_rectangle([36, 22, 470, 78], 8, fill=(44, 51, 39), outline=(89, 99, 78), width=2)
    d.text((52, 30), "ARA 496 · Analista de Logs", font=fonte(21, True), fill=(238, 245, 230))
    d.text((52, 56), "ouça o que seus logs estão tentando dizer", font=fonte(12), fill=(169, 189, 160))
    d.ellipse([742, 32, 754, 44], fill=(87, 255, 138))
    d.text((640, 52), "127.0.0.1:4960", font=fonte(12), fill=(143, 174, 148))
    # bancada do osciloscópio
    d.rounded_rectangle([36, 96, 784, 404], 20, fill=(51, 59, 45), outline=(92, 104, 80), width=2)
    d.rounded_rectangle([56, 114, 648, 368], 30, fill=(28, 33, 26))
    d.rounded_rectangle([72, 128, 632, 354], 24, fill=(8, 28, 14))
    for (cx, cy) in [(70, 128), (634, 128), (70, 354), (634, 354)]:
        d.ellipse([cx - 6, cy - 6, cx + 6, cy + 6], fill=(109, 120, 97))
        d.line([(cx - 4, cy + 3), (cx + 4, cy - 3)], fill=(57, 65, 47), width=2)
    x0, x1, y0, y1 = 96, 612, 150, 330
    for i in range(11):
        x = x0 + i * (x1 - x0) / 10
        d.line([(x, y0), (x, y1)], fill=(29, 58, 36))
    for i in range(6):
        y = y0 + i * (y1 - y0) / 5
        d.line([(x0, y), (x1, y)], fill=(29, 58, 36))
    pontos = r["linha_do_tempo"]
    maximo = max(p["total"] for p in pontos)
    px = lambda i: x0 + i * (x1 - x0) / (len(pontos) - 1)
    py = lambda v: y1 - v / maximo * (y1 - y0)
    limite = max(1, int(len(pontos) * progresso))
    larg = max(2, (x1 - x0) / len(pontos) * 0.7)
    for i, p in enumerate(pontos[:limite]):
        if p["erros"]:
            d.rectangle([px(i) - larg / 2, py(p["erros"]), px(i) + larg / 2, y1], fill=(232, 163, 61, 215))
    # limiar de pico (2x a média)
    y_lim = py(r["media_por_balde"] * 2)
    for x in range(int(x0), int(x1), 12):
        d.line([(x, y_lim), (x + 6, y_lim)], fill=(255, 215, 94, 120))
    linha = [(px(i), py(p["total"])) for i, p in enumerate(pontos[:limite])]
    if len(linha) > 1:
        d.line(linha, fill=(87, 255, 138, 90), width=7)   # brilho do fósforo
        d.line(linha, fill=(87, 255, 138), width=3)
    d.ellipse([linha[-1][0] - 4, linha[-1][1] - 4, linha[-1][0] + 4, linha[-1][1] + 4], fill=(214, 255, 224))
    ip = next(i for i, p in enumerate(pontos) if p["rotulo"] == r["pico"]["rotulo"])
    if ip < limite:
        d.ellipse([px(ip) - 9, py(pontos[ip]["total"]) - 9, px(ip) + 9, py(pontos[ip]["total"]) + 9],
                  outline=(255, 215, 94), width=2)
        d.text((px(ip), py(pontos[ip]["total"]) - 30), f"pico {r['pico']['rotulo']} · {r['pico']['total']}",
               font=fonte(13, True), fill=(255, 215, 94), anchor="ma")
    for i in (0, len(pontos) // 2, len(pontos) - 1):
        d.text((px(i), 336), pontos[i]["rotulo"], font=fonte(12), fill=(143, 174, 148), anchor="ma")
    # fones pendurados
    d.arc([672, 112, 768, 196], 180, 360, fill=(35, 42, 30), width=10)
    d.rounded_rectangle([664, 148, 688, 184], 9, fill=(57, 65, 47), outline=(20, 24, 18), width=2)
    d.rounded_rectangle([752, 148, 776, 184], 9, fill=(57, 65, 47), outline=(20, 24, 18), width=2)
    d.rounded_rectangle([671, 157, 681, 175], 5, fill=(87, 255, 138, 140))
    d.rounded_rectangle([759, 157, 769, 175], 5, fill=(87, 255, 138, 140))
    # VU da taxa de erro
    d.rounded_rectangle([664, 202, 776, 262], 8, fill=(239, 230, 200), outline=(184, 171, 126), width=2)
    fracao = min(1.0, r["taxa_erro_percentual"] / 25)
    ang = math.pi * (0.82 - fracao * 0.64)
    d.line([(720, 252), (720 + 44 * math.cos(ang), 252 - 44 * math.sin(ang))], fill=(194, 59, 46), width=3)
    d.ellipse([716, 248, 724, 256], fill=(57, 65, 47))
    d.text((720, 206), "TAXA DE ERRO", font=fonte(10), fill=(107, 95, 54), anchor="ma")
    # botão giratório da sensibilidade (gira com a varredura)
    cx, cy, raio = 720, 316, 34
    for grau in range(0, 360, 15):
        a = math.radians(grau)
        d.line([(cx + (raio - 5) * math.cos(a), cy + (raio - 5) * math.sin(a)),
                (cx + raio * math.cos(a), cy + raio * math.sin(a))], fill=(89, 99, 78), width=4)
    d.ellipse([cx - raio + 8, cy - raio + 8, cx + raio - 8, cy + raio - 8], fill=(57, 65, 47), outline=(35, 42, 30), width=2)
    a = math.radians(-90 + 120 * progresso)
    d.line([(cx, cy), (cx + 20 * math.cos(a), cy + 20 * math.sin(a))], fill=(255, 215, 94), width=4)
    d.text((cx, cy + raio + 6), "SENSIBILIDADE", font=fonte(10), fill=(195, 212, 184), anchor="ma")
    # rodapé com os números reais
    d.text((36, 416),
           f"{r['interpretadas']} linhas · {r['erros']} erros ({r['taxa_erro_percentual']:.2f}%) · "
           f"pico {r['pico']['rotulo']} com {r['pico']['total']} ({r['fator_pico']:.2f}x a média)".replace(".", ","),
           font=fonte(14, True), fill=(207, 227, 207))
    d.text((36, 438), f"IP mais ativo {r['ip_mais_ativo']} · caminho {r['caminho_mais_visto']} · análise 100% local",
           font=fonte(12), fill=(143, 174, 148))
    return img


def main():
    r = relatorio_demo()
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    desenhar(r, 1.0).save(assets / "print.png")
    quadros = [desenhar(r, (i + 1) / 24) for i in range(24)]
    quadros += [quadros[-1]] * 6  # segura o quadro final
    quadros[0].save(assets / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=90, loop=0)
    print(f"print.png e demo.gif gerados da demo real: pico {r['pico']['rotulo']}={r['pico']['total']}, "
          f"erros={r['erros']}, linhas={r['interpretadas']}")


if __name__ == "__main__":
    sys.exit(main())
