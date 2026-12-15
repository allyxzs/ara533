#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): folha de partitura
com metrônomo cujo pêndulo oscila. Dados reais da demo (Dó maior, 72 bpm)."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(__file__), "..")
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
SERIF_I = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Italic.ttf"


def fonte(p, tam):
    return ImageFont.truetype(p, tam)


def cena(angulo_graus, batida):
    img = Image.new("RGB", (820, 460), (58, 42, 28))
    d = ImageDraw.Draw(img)
    for x in range(0, 820, 90):  # tábuas da mesa/estante
        d.rectangle([x, 0, x + 44, 460], fill=(51, 37, 23))
    d.rounded_rectangle([36, 26, 600, 434], 4, fill=(251, 246, 233), outline=(216, 201, 168))
    d.text((318, 44), "Professor de Música", font=fonte(SERIF_B, 27), fill=(43, 33, 24), anchor="ma")
    d.text((318, 80), "ARA 533 · escala de Dó maior · 72 bpm", font=fonte(SERIF_I, 16), fill=(107, 91, 69), anchor="ma")
    # pauta
    for i in range(5):
        y = 140 + i * 18
        d.line([70, y, 566, y], fill=(74, 59, 42), width=2)
    d.text((84, 182), "𝄞", font=fonte("/usr/share/fonts/truetype/noto/NotoMusic-Regular.ttf", 92), fill=(43, 33, 24), anchor="lm")
    notas = [("C", 212), ("D", 203), ("E", 194), ("F", 185), ("G", 176), ("A", 167), ("B", 158)]
    for i, (nome, y) in enumerate(notas):
        x = 168 + i * 56
        cor = (192, 57, 43) if i == batida % 7 else (43, 33, 24)
        d.ellipse([x - 13, y - 9, x + 13, y + 9], fill=cor)
        d.line([x + 12, y, x + 12, y - 56], fill=cor, width=3)
        d.text((x, 238), nome, font=fonte(SERIF_B, 17), fill=(43, 33, 24), anchor="ma")
    d.line([558, 140, 558, 212], fill=(43, 33, 24), width=2)
    d.line([563, 140, 563, 212], fill=(43, 33, 24), width=6)
    linhas = ["Plano 30 min × 5 dias = 150 min/semana",
              "Aquecimento 5 · Técnica 8 · Teoria 6",
              "Repertório 8 · Revisão livre 3",
              "Semana de exemplo: 200 min praticados",
              "A4 = 440,00 Hz · C4 = 261,63 Hz"]
    for i, t in enumerate(linhas):
        d.text((78, 288 + i * 28), t, font=fonte(SERIF, 18), fill=(43, 33, 24))
    # metrônomo de madeira
    d.polygon([(668, 70), (748, 70), (786, 400), (630, 400)], fill=(122, 74, 33), outline=(62, 40, 18))
    d.polygon([(684, 92), (732, 92), (752, 360), (664, 360)], fill=(46, 31, 16))
    cx, cy, comp = 708, 352, 215
    a = math.radians(angulo_graus)
    px, py = cx + comp * math.sin(a), cy - comp * math.cos(a)
    d.line([cx, cy, px, py], fill=(232, 217, 176), width=4)
    wx, wy = cx + 150 * math.sin(a), cy - 150 * math.cos(a)
    d.rounded_rectangle([wx - 15, wy - 10, wx + 15, wy + 10], 3, fill=(201, 162, 39))
    d.ellipse([cx - 8, cy - 8, cx + 8, cy + 8], fill=(201, 162, 39))
    d.text((708, 408), "72 bpm", font=fonte(SERIF_B, 22), fill=(251, 246, 233), anchor="ma")
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    cena(-17, 0).save(os.path.join(ROOT, "assets", "print.png"))
    quadros = []
    for i in range(12):
        ang = 17 * math.sin(2 * math.pi * i / 12)
        quadros.append(cena(ang, i))
    quadros[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets gerados: print.png, demo.gif (12 quadros)")


if __name__ == "__main__":
    main()
