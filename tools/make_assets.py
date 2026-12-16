#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 116 (PIL, determinístico).
Cena: grafite, vidro, neon lima; medidor-herói com número gigante à
esquerda e achados à direita. No GIF a senha fraca vira frase-senha e
o medidor sobe."""
import os
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ASSETS = os.path.join(RAIZ, "assets")
W, H = 1080, 620
SANS = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
SANS_B = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
def f(t, b=False): return ImageFont.truetype(SANS_B if b else SANS, t)
BG=(23,24,28); VIDRO=(36,37,43); BORDA=(74,76,86); TEXTO=(244,244,245)
SUAVE=(161,161,170); LIMA=(182,255,60); VERMELHO=(248,113,113); AMARELO=(251,191,36)

ESTADOS=[
 ("123456",0,"muito fraca",VERMELHO,
  [("✗ Está entre as senhas mais usadas do mundo",VERMELHO),
   ("✗ Curta demais e só números",VERMELHO),
   ("Comprimento vence complexidade.",TEXTO)]),
 ("futebol2024",28,"fraca",AMARELO,
  [("✗ Palavra comum + ano no fim",AMARELO),
   ("✗ Sequência previsível",AMARELO),
   ("Nunca reutilize a mesma senha.",TEXTO)]),
 ("rio pedra nuvem bicicleta 42",90,"excelente",LIMA,
  [("✓ Frase-senha: longa e fácil de lembrar",LIMA),
   ("✓ Comprimento generoso (28 caracteres)",LIMA),
   ("Guarde num gerenciador + ative o 2FA.",TEXTO)]),
]

def cena(estado):
    senha,pontos,nivel,cor,achados=estado
    img=Image.new("RGB",(W,H),BG); d=ImageDraw.Draw(img,"RGBA")
    for i in range(80):
        d.ellipse([800-i*3,-300-i*2,1280+i*3,180+i*2],fill=(182,255,60,2))
    d.text((48,40),"116 · Segurança Digital Básica",font=f(36,True),fill=TEXTO)
    d.text((48,88),"senhas, golpes e hábitos seguros para todos",font=f(17),fill=SUAVE)
    for i,t in enumerate(["Senha","Hábitos","Farejar golpe"]):
        x=700+i*118
        d.rounded_rectangle([x,44,x+108,80],18,fill=LIMA if i==0 else VIDRO,outline=BORDA)
        d.text((x+54,62),t,font=f(14,True),fill=(26,46,5) if i==0 else TEXTO,anchor="mm")
    d.rounded_rectangle([48,128,428,540],24,fill=VIDRO,outline=BORDA,width=2)
    d.text((238,250),str(pontos),font=f(120,True),fill=cor,anchor="mm")
    d.text((238,330),"/100 · "+nivel,font=f(21,True),fill=TEXTO,anchor="mm")
    d.rounded_rectangle([88,372,388,392],10,fill=(60,61,68))
    d.rounded_rectangle([88,372,88+300*pontos//100,392],10,fill=cor)
    d.text((238,432),"força bruta offline: estimativa",font=f(14),fill=SUAVE,anchor="mm")
    d.text((238,456),"educacional, não garantia",font=f(14),fill=SUAVE,anchor="mm")
    d.rounded_rectangle([452,128,1032,540],24,fill=VIDRO,outline=BORDA,width=2)
    d.text((484,156),"SENHA PARA TESTAR (SÓ LOCAL)",font=f(12,True),fill=LIMA)
    d.rounded_rectangle([484,182,1000,236],16,fill=(10,10,12),outline=LIMA)
    d.text((504,209),senha,font=ImageFont.truetype(MONO,18),fill=TEXTO,anchor="lm")
    d.text((484,266),"O QUE A ANÁLISE ACHOU",font=f(12,True),fill=LIMA)
    for i,(texto,cor_linha) in enumerate(achados):
        y=296+i*66
        d.rounded_rectangle([484,y,1000,y+52],14,fill=(10,10,12))
        d.text((504,y+26),texto,font=f(16),fill=cor_linha,anchor="lm")
    d.rounded_rectangle([484,500,1000,524],8,outline=(90,110,50))
    d.text((742,512),"a senha não é guardada nem registrada",font=f(13),fill=SUAVE,anchor="mm")
    return img

os.makedirs(ASSETS,exist_ok=True)
cena(ESTADOS[2]).save(os.path.join(ASSETS,"print.png"))
quadros=[cena(ESTADOS[0])]*2+[cena(ESTADOS[1])]*2+[cena(ESTADOS[2])]*4
quadros[0].save(os.path.join(ASSETS,"demo.gif"),save_all=True,append_images=quadros[1:],duration=750,loop=0)
print("print.png e demo.gif gerados")
