#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (960x540): teatro de
fantoches desenhado com PIL a partir da saída REAL de
`./bin/ara932 demo` — crenças e previsões parseadas na hora.
Personagens fictícios; simulação rotulada."""
import math
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 960, 540
FD = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tam):
    return ImageFont.truetype(FD + nome, tam)


SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)  # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif.ttf", t)  # noqa: E731
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)  # noqa: E731

FUNDO = (42, 26, 18)
CREME = (246, 231, 200)
OURO = (201, 164, 92)
VERMELHO = (142, 35, 35)
PERSONAGENS = [  # nome, cor da roupa, cor do cabelo, formato do balão
    ("Lia", (176, 58, 48), (90, 58, 34), "nuvem"),
    ("Rui", (46, 111, 142), (42, 26, 18), "oval"),
    ("Bia", (63, 125, 78), (176, 125, 43), "estrela"),
]


def ler_demo():
    saida = subprocess.run([str(RAIZ / "bin" / "ara932"), "demo"],
                           capture_output=True, text=True, check=True, cwd=RAIZ).stdout
    crencas = {}
    atual = None
    for linha in saida.splitlines():
        m = re.match(r"^  (\w+) \(quer (\w+)\)", linha)
        if m:
            atual = m.group(1)
            crencas[atual] = {}
            continue
        m = re.match(r"^    acredita que (\w+) está em (\S+)\s+real: (\S+)\s+crença (\w+)", linha)
        if m and atual:
            crencas[atual][m.group(1)] = (m.group(2), m.group(3), m.group(4))
    esperado = {"Lia": ("cesta", "caixa", "falsa"),
                "Rui": ("caixa", "caixa", "verdadeira"),
                "Bia": ("caixa", "caixa", "verdadeira")}
    for nome, esp in esperado.items():
        if crencas.get(nome, {}).get("bolinha") != esp:
            sys.exit(f"demo inesperada: {nome} bolinha = {crencas.get(nome, {}).get('bolinha')}")
    if "Lia vai procurar bolinha em cesta" not in saida:
        sys.exit("demo inesperada: previsão da Lia não encontrada")
    return crencas


def balao(d, cx, cy, formato, linhas, selo=None):
    if formato == "nuvem":
        for dx, dy, rx, ry in [(0, 0, 105, 46), (-62, 14, 52, 32), (62, 14, 52, 32),
                               (-34, -26, 56, 32), (36, -26, 56, 32)]:
            d.ellipse([cx + dx - rx, cy + dy - ry, cx + dx + rx, cy + dy + ry],
                      fill=(255, 248, 231))
    elif formato == "oval":
        d.ellipse([cx - 112, cy - 48, cx + 112, cy + 48], fill=(234, 242, 226),
                  outline=(63, 125, 78), width=3)
    else:  # estrela
        pontos = []
        for i in range(24):
            ang = math.pi * i / 12 - math.pi / 2
            r = 1.0 if i % 2 == 0 else 0.78
            pontos.append((cx + 118 * r * math.cos(ang), cy + 56 * r * math.sin(ang)))
        d.polygon(pontos, fill=(253, 238, 201))
    y = cy - 16 * (len(linhas) - 1)
    for linha in linhas:
        d.text((cx, y), linha, font=MONO(15), fill=(42, 26, 18), anchor="mm")
        y += 32
    if selo:
        texto, cor = selo
        d.text((cx, cy + 62), texto, font=MONO(13), fill=cor, anchor="mm")


def fantoche(d, cx, base_y, roupa, cabelo, nome, quer, inclinacao=0):
    # fios
    for dx in (-34, 0, 34):
        for y in range(232, base_y - 168, 12):
            d.line([(cx + dx + inclinacao, y), (cx + dx + inclinacao, y + 6)],
                   fill=(216, 185, 138), width=2)
    # corpo e cabeça
    d.polygon([(cx - 52 + inclinacao, base_y), (cx - 30 + inclinacao, base_y - 92),
               (cx + 30 + inclinacao, base_y - 92), (cx + 52 + inclinacao, base_y)],
              fill=roupa, outline=(0, 0, 0))
    hy = base_y - 128
    d.ellipse([cx - 38 + inclinacao, hy - 38, cx + 38 + inclinacao, hy + 38],
              fill=(232, 195, 154), outline=(90, 58, 34), width=3)
    d.pieslice([cx - 40 + inclinacao, hy - 46, cx + 40 + inclinacao, hy + 18],
               180, 360, fill=cabelo)
    for dx in (-14, 14):
        d.ellipse([cx + dx - 4 + inclinacao, hy - 6, cx + dx + 4 + inclinacao, hy + 5],
                  fill=(42, 26, 18))
    d.arc([cx - 14 + inclinacao, hy + 6, cx + 14 + inclinacao, hy + 28], 15, 165,
          fill=(42, 26, 18), width=3)
    d.text((cx, base_y + 18), nome, font=SERIF_B(20), fill=CREME, anchor="mm")
    d.text((cx, base_y + 42), f"quer: {quer}", font=MONO(12), fill=(227, 196, 145),
           anchor="mm")


def cena(crencas, ato=3, bolinha_x=1.0, fase=0):
    """ato 0: todos veem a cesta · 1: Rui move (Lia fora) ·
    2: Lia volta com falsa crença · 3: previsões."""
    img = Image.new("RGB", (L, A), FUNDO)
    d = ImageDraw.Draw(img, "RGBA")
    # frontão
    d.rectangle([0, 0, L, 54], fill=(58, 33, 19))
    d.text((L // 2, 27), "ARA 932 · Teatro de Fantoches — Teoria da Mente",
           font=SERIF_B(23), fill=CREME, anchor="mm")
    # cortinas laterais e bambolina
    for lado in (0, 1):
        x0 = 0 if lado == 0 else L - 76
        for i in range(6):
            cor = VERMELHO if i % 2 == 0 else (109, 24, 24)
            d.rectangle([x0 + i * 13, 54, x0 + i * 13 + 13, 452], fill=cor)
    for x in range(0, L, 34):
        d.pieslice([x - 6, 40, x + 40, 92], 0, 180, fill=VERMELHO)
    d.line([(0, 78), (L, 78)], fill=OURO, width=4)
    # tábuas do palco
    for x in range(76, L - 76, 92):
        d.rectangle([x, 452, x + 88, 492], fill=(90, 58, 34), outline=(58, 33, 19))
    # cesta (esquerda) e caixa (direita) no chão do palco
    d.polygon([(106, 452), (116, 414), (172, 414), (182, 452)], fill=(176, 125, 43),
              outline=(90, 58, 34))
    d.text((144, 466), "cesta", font=MONO(12), fill=CREME, anchor="mm")
    d.rectangle([788, 408, 856, 452], fill=(120, 84, 48), outline=(58, 33, 19), width=3)
    d.line([(788, 408), (856, 452)], fill=(58, 33, 19), width=2)
    d.line([(856, 408), (788, 452)], fill=(58, 33, 19), width=2)
    d.text((822, 466), "caixa", font=MONO(12), fill=CREME, anchor="mm")
    # a bolinha: na cesta (ato 0), a caminho (ato 1) ou na caixa
    bx = 144 + (822 - 144) * bolinha_x
    by = 404 - 46 * math.sin(math.pi * bolinha_x) if 0 < bolinha_x < 1 else 404
    d.ellipse([bx - 15, by - 15, bx + 15, by + 15], fill=(209, 75, 63),
              outline=(109, 24, 24), width=3)
    d.ellipse([bx - 6, by - 9, bx + 3, by - 1], fill=(255, 220, 200))

    quer = {"Lia": "bolinha", "Rui": "carrinho", "Bia": "bolinha"}
    for i, (nome, roupa, cabelo, formato) in enumerate(PERSONAGENS):
        cx = 250 + i * 230
        inclinacao = -26 if (ato == 1 and nome == "Lia") else 0
        if ato == 0:
            linhas, selo = ["bolinha em", "cesta"], None
        elif ato == 1:
            linhas = ["(fora do palco)"] if nome == "Lia" else ["bolinha em", "caixa"]
            selo = None
        else:
            acreditado, real, tipo = crencas[nome]["bolinha"]
            linhas = ["bolinha em", acreditado]
            selo = ("✗ falsa crença", (255, 150, 130)) if tipo == "falsa" \
                else ("✓ crença verdadeira", (140, 220, 150))
        balanco = int(4 * math.sin(fase * 1.3 + i * 2.1))
        balao(d, cx + inclinacao, 150 + balanco, formato, linhas,
              selo if ato >= 2 else None)
        fantoche(d, cx, 452 + balanco, roupa, cabelo, nome, quer[nome], inclinacao)
    legendas = {
        0: "Ato 1 — todos veem a bolinha na cesta",
        1: "Ato 2 — Lia sai; Rui guarda a bolinha na caixa (Bia vê)",
        2: "Ato 3 — Lia volta acreditando que está na cesta: falsa crença",
        3: "Previsão: Lia procura na cesta (não acha) · Bia vai à caixa (acha) — a ação segue a crença",
    }
    d.text((L // 2, 514), legendas[ato], font=SERIF_I(16), fill=(227, 196, 145),
           anchor="mm")
    return img


def main():
    crencas = ler_demo()
    cena(crencas, ato=3).save(RAIZ / "assets" / "print.png")
    quadros = [cena(crencas, ato=0, fase=f) for f in range(3)]
    for i in range(1, 5):  # bolinha voa da cesta para a caixa
        quadros.append(cena(crencas, ato=1, bolinha_x=i / 4, fase=2 + i))
    quadros += [cena(crencas, ato=2, fase=6 + f) for f in range(3)]
    quadros += [cena(crencas, ato=3, fase=9 + f) for f in range(4)]
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=520, loop=0)
    print(f"assets gerados: print.png e demo.gif ({len(quadros)} quadros)")


if __name__ == "__main__":
    main()
