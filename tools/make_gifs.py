#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) com PIL.

Desenha o quadro de chaves da portaria da demo fictícia: ganchos numerados
de latão, etiquetas de papel penduradas e o livro de ocorrências embaixo.
Nenhum dado real — os nomes e valores são os da demo embutida.
"""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
W, H = 820, 460
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
SERIF_I = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Italic.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
MONO_B = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"


def fonte(caminho, tamanho):
    return ImageFont.truetype(caminho, tamanho)


# (nome, detalhe, selo, cor do selo) — ordem alfabética da demo
ETIQUETAS = [
    ("api.crt", "expira 22d", "revisar", "#b7791f"),
    ("backup.p12", "não aberto", "anotado", "#31597a"),
    ("deploy.pem", "perm 0640", "agir agora", "#b3261e"),
    ("id_ecdsa", "privada", "anotado", "#31597a"),
    ("id_ed25519", "perm 0600", "em ordem", "#2e6b4f"),
    ("id_ed25519.pub", "pública", "em ordem", "#2e6b4f"),
    ("id_ed25519-cert", "cert. SSH", "em ordem", "#2e6b4f"),
    ("id_rsa", "perm 0644", "agir agora", "#b3261e"),
    ("id_rsa.pub", "pública", "em ordem", "#2e6b4f"),
    ("known_hosts", "não lido", "em ordem", "#2e6b4f"),
    ("legado.crt", "vencido", "agir agora", "#b3261e"),
    ("servidor.crt", "expira 169d", "em ordem", "#2e6b4f"),
]


def desenhar(quantas, mostrar_livro):
    img = Image.new("RGB", (W, H), "#22392e")
    d = ImageDraw.Draw(img)
    for y in range(0, H, 26):  # textura discreta da parede
        d.line([(0, y), (W, y)], fill="#274233")
    d.text((36, 22), "ARA 456 Chaveiro", font=fonte(SERIF, 30), fill="#f4ecd9")
    d.text((38, 60), "Cada chave no seu gancho, nenhum segredo na etiqueta.",
           font=fonte(SERIF_I, 15), fill="#cfe0d2")
    d.text((560, 30), "127.0.0.1:4560", font=fonte(MONO, 14), fill="#d9b45b")
    # Quadro de madeira
    d.rectangle([28, 92, 792, 356], fill="#5b3a1e", outline="#3f2812", width=5)
    d.rectangle([40, 104, 780, 344], fill="#6f4725")
    for x in range(40, 781, 92):  # tábuas
        d.line([(x, 104), (x, 344)], fill="#65401f", width=2)
    d.text((410, 112), "Q U A D R O   D E   C H A V E S", font=fonte(MONO, 12),
           fill="#e8d9b8", anchor="ma")
    # Ganchos + etiquetas (6 por fileira)
    for i, (nome, detalhe, selo, cor) in enumerate(ETIQUETAS):
        col, lin = i % 6, i // 6
        cx = 102 + col * 123
        topo = 142 + lin * 104
        d.ellipse([cx - 12, topo, cx + 12, topo + 24], outline="#d9b45b", width=4)
        d.text((cx, topo + 5), str(i + 1), font=fonte(MONO_B, 11),
               fill="#f4ecd9", anchor="ma")
        if i >= quantas:
            continue
        d.line([(cx, topo + 24), (cx, topo + 36)], fill="#c9b48a", width=2)
        x0, y0, x1, y1 = cx - 56, topo + 36, cx + 56, topo + 94
        d.rectangle([x0, y0, x1, y1], fill="#fff8e6", outline="#c9b48a")
        for yy in range(y0 + 20, y1 - 4, 14):  # pauta
            d.line([(x0 + 5, yy), (x1 - 5, yy)], fill="#d8e2ee")
        d.ellipse([cx - 5, y0 + 4, cx + 5, y0 + 14], fill="#6f4725",
                  outline="#a33b2a", width=2)
        nome_curto = nome if len(nome) <= 15 else nome[:14] + "…"
        d.text((cx, y0 + 17), nome_curto, font=fonte(MONO_B, 10),
               fill="#2b2118", anchor="ma")
        d.text((cx, y0 + 32), detalhe, font=fonte(MONO, 10),
               fill="#31597a", anchor="ma")
        d.rounded_rectangle([cx - 34, y0 + 45, cx + 34, y0 + 58], radius=6,
                            outline=cor, width=1)
        d.text((cx, y0 + 46), selo, font=fonte(MONO, 9), fill=cor, anchor="ma")
    # Livro de ocorrências
    d.rectangle([28, 368, 792, 436], fill="#fffdf4", outline="#c9b48a")
    for yy in range(392, 436, 15):
        d.line([(40, yy), (780, yy)], fill="#d8e2ee")
    d.text((44, 376), "Livro de ocorrências", font=fonte(SERIF, 16), fill="#2b2118")
    if mostrar_livro:
        d.text((44, 400), "2 críticos · 1 alto · 2 avisos · 2 infos — permissão aberta e certificado vencido primeiro.",
               font=fonte(MONO, 11.5), fill="#7a2d1d")
        d.text((44, 416), "Chave privada nunca aberta: só nome, tipo, idade, permissão e expiração pública.",
               font=fonte(MONO, 11.5), fill="#2e6b4f")
    return img


def main():
    quadros = [desenhar(0, False), desenhar(4, False), desenhar(8, False),
               desenhar(12, False), desenhar(12, True), desenhar(12, True)]
    destino = RAIZ / "assets"
    destino.mkdir(exist_ok=True)
    quadros[-1].save(destino / "print.png")
    quadros[0].save(destino / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=[700, 600, 600, 700, 1600, 400],
                    loop=0)
    print("assets/demo.gif e assets/print.png gerados (820x460)")


if __name__ == "__main__":
    main()
