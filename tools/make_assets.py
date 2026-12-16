#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): o mapa do tesouro
em pergaminho — ilhas-endpoint com X, rota pontilhada, bússola e navio;
o GIF avança a rota e o navio navega."""
from PIL import Image, ImageDraw, ImageFont
import math, os

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
W, H = 820, 460
ILHAS = [(170, 250, "GET /produtos"), (330, 190, "GET /produtos/{id}"),
         (490, 262, "POST /pedidos"), (620, 192, "GET /clientes/{id}"),
         (712, 286, "DELETE /carrinho/{id}")]


def fonte(tam, negrito=False):
    nomes = ["/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
             else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
             "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]
    for n in nomes:
        if os.path.exists(n):
            return ImageFont.truetype(n, tam)
    return ImageFont.load_default()


def cena(quadro=0):
    img = Image.new("RGB", (W, H), (201, 168, 106))
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([18, 18, 802, 442], 14, fill=(242, 226, 186),
                        outline=(169, 124, 63), width=3)
    d.rounded_rectangle([32, 32, 788, 428], 10, outline=(196, 160, 94), width=2)
    d.text((410, 64), "ARA 756 · Explorador de APIs", font=fonte(31, True),
           fill=(93, 61, 23), anchor="mm")
    d.text((410, 94), "X MARCA O ENDPOINT · 127.0.0.1:7560", font=fonte(14),
           fill=(138, 90, 36), anchor="mm")
    # bússola
    cx, cy = 112, 160
    d.ellipse([cx - 36, cy - 36, cx + 36, cy + 36], outline=(138, 90, 36), width=2)
    d.polygon([(cx, cy - 34), (cx + 8, cy), (cx, cy + 34), (cx - 8, cy)],
              fill=(143, 29, 20))
    d.polygon([(cx - 34, cy), (cx, cy + 8), (cx + 34, cy), (cx, cy - 8)],
              fill=(51, 86, 110))
    d.text((cx, cy - 50), "N", font=fonte(18, True), fill=(93, 61, 23), anchor="mm")
    # rota pontilhada até onde o navio já navegou
    pontos = [(92, 372)] + [(x, y) for x, y, _ in ILHAS]
    revelados = min(len(pontos), 2 + quadro // 3)
    for a, b in zip(pontos, pontos[1:revelados]):
        passos = 16
        for i in range(passos):
            if i % 2 == 0:
                x = a[0] + (b[0] - a[0]) * i / passos
                y = a[1] + (b[1] - a[1]) * i / passos - 14 * math.sin(math.pi * i / passos)
                d.ellipse([x - 3, y - 3, x + 3, y + 3], fill=(143, 29, 20))
    # ilhas com X
    for i, (x, y, rotulo) in enumerate(ILHAS):
        d.ellipse([x - 66, y - 6, x + 66, y + 40], fill=(217, 189, 127),
                  outline=(169, 124, 63), width=2)
        d.line([(x - 44, y + 14), (x - 36, y - 18)], fill=(61, 90, 69), width=4)
        d.arc([x - 58, y - 34, x - 14, y - 2], 200, 340, fill=(61, 90, 69), width=4)
        if i + 2 <= revelados or quadro >= 12:
            d.line([(x + 14, y - 22), (x + 34, y - 2)], fill=(143, 29, 20), width=6)
            d.line([(x + 34, y - 22), (x + 14, y - 2)], fill=(143, 29, 20), width=6)
        d.text((x, y + 54), rotulo, font=fonte(13, True), fill=(51, 86, 110),
               anchor="mm")
    # navio navegando
    t = min(1.0, quadro / 13)
    nx = 92 + (ILHAS[-1][0] - 92) * t
    ny = 372 + (ILHAS[-1][1] + 30 - 372) * t - 26 * math.sin(math.pi * t)
    d.polygon([(nx - 30, ny), (nx + 30, ny), (nx + 18, ny + 16), (nx - 18, ny + 16)],
              fill=(138, 90, 36), outline=(93, 61, 23))
    d.line([(nx, ny), (nx, ny - 44)], fill=(93, 61, 23), width=4)
    d.polygon([(nx, ny - 44), (nx + 28, ny - 8), (nx, ny - 8)],
              fill=(247, 239, 218), outline=(93, 61, 23))
    d.polygon([(nx, ny - 38), (nx - 22, ny - 8), (nx, ny - 8)],
              fill=(247, 239, 218), outline=(93, 61, 23))
    d.text((410, 414), "diário: 8 chamadas · 75,0% de sucesso · média 69,1 ms",
           font=fonte(15), fill=(93, 61, 23), anchor="mm")
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(quadro=99).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(q) for q in range(14)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=200, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
