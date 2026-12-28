"""Cobro en una sola pantalla (pedido del Dueño, 2026-12-26). Uso: python3 gen.py"""
import base64, os
A = os.path.dirname(os.path.abspath(__file__))
F = "/home/arod/Projects/pos/frontend/node_modules/@fontsource-variable/inter/files/inter-latin-wght-normal.woff2"
b = base64.b64encode(open(F, "rb").read()).decode()
CSS = """@font-face{font-family:Inter;font-weight:100 900;src:url(data:font/woff2;base64,%s)}
*{box-sizing:border-box}body{margin:0;padding:28px;background:#5d6673;font:14px/1.35 Inter;color:#14202e}
.g{display:grid;grid-template-columns:780px 780px;gap:28px 32px}.c h2{color:#fff;font-size:17px;margin:0 0 8px}
.v{background:#fff;border-radius:10px;overflow:hidden;height:470px;display:flex;flex-direction:column}
.h{background:#13315c;color:#fff;padding:14px 16px;font-size:19px;font-weight:800;display:flex;justify-content:space-between}
.b{flex:1;padding:14px 16px;display:flex;flex-direction:column;gap:12px}
.t{background:#ffc627;border-radius:8px;padding:8px 16px;display:flex;align-items:center;color:#0e2647;font-weight:700}
.t i{flex:1}.t small{font-size:13px;font-weight:600;margin-right:14px}.t b{font-size:40px;font-weight:900;letter-spacing:-.03em;line-height:1.1}
.p{display:flex;gap:8px}.p div{flex:1;display:flex;align-items:center;gap:8px;height:38px;border:1px solid #d3dae3;border-radius:6px;padding:0 6px 0 12px}
.p span{flex:1}.p .ok{color:#1b6e3c;font-weight:700;font-size:12.5px;flex:none;padding-right:6px}.p button{border:0;background:none;color:#b3261e;font:700 15px Inter;width:28px}
.m{display:flex;border:1px solid #8793a3}.m span{flex:1;text-align:center;padding:10px 0;font-weight:700;border-left:1px solid #8793a3}.m span:first-child{border:0}.m .on{background:#13315c;color:#fff}
.r{display:flex;gap:10px;align-items:end}label{font-size:12.5px;font-weight:600;color:#4a5766;display:block}
.in{height:40px;border:2px solid #13315c;border-radius:6px;width:170px;display:flex;align-items:center;justify-content:space-between;padding:0 12px;font-size:16px;margin-top:3px}
.bt{height:40px;border:1px solid #8793a3;border-radius:6px;padding:0 16px;display:inline-flex;align-items:center;font-weight:700;background:#fff}
.x{border:2px solid #13315c;border-radius:8px;padding:12px 16px;display:flex;justify-content:space-between;align-items:center;font-weight:700}.x b{font-size:28px;font-weight:900}
.w{background:#fff6e5;border:1px solid #e8cf9b;color:#8a4b00;border-radius:6px;padding:10px 12px;font-weight:700}
.cu{display:flex;justify-content:space-between;align-items:center;border:1px solid #d3dae3;border-radius:6px;padding:5px 6px 5px 12px;font-weight:700;margin-top:3px}
.f{background:#eef1f5;border-top:1px solid #d3dae3;padding:12px 16px;display:flex;gap:12px;align-items:center}.f i{flex:1}
.go{height:48px;background:#13315c;color:#fff;border-radius:8px;font-weight:800;font-size:16px;width:250px;display:grid;place-items:center}
.ck{display:flex;gap:8px;align-items:center}.ck:before{content:"";width:17px;height:17px;border:1.5px solid #8793a3;border-radius:3px;background:#fff}""" % b
M = ["Efectivo", "Transferencia", "QR", "Tarjeta", "Fiado"]
def med(on): return '<div class="m">' + "".join(f'<span class="{"on" if m == on else ""}">{m}</span>' for m in M) + "</div>"
def band(r, n, t=""): return f'<div class="t">{r}<i></i><small>{t}</small><b>{n}</b></div>'
def ef(v): return f'<div class="r"><div><label>Recibió</label><div class="in">{v or "&nbsp;"}<span>$</span></div></div><span class="bt">Justo</span><i style="flex:1"></i>' + "".join(f'<span class="bt">{x}</span>' for x in ["$1.000", "$2.000", "$10.000", "$20.000"]) + "</div>"
def cta(m, n): return f'<div class="r"><div><label>Monto</label><div class="in">{m}<span>$</span></div></div><div style="flex:1"><label>Cuenta que cobra</label><div class="cu">{n}<span class="bt" style="height:30px">Cambiar</span></div></div></div>'
FAC = '<div style="display:flex;justify-content:space-between"><span>Sin factura</span><span class="ck">Hacer factura por esta venta</span></div>'
def ven(tit, cuerpo, boton): return f'<div class="c"><h2>{tit}</h2><div class="v"><div class="h">Cobrar el ticket<span>✕</span></div><div class="b">{cuerpo}</div><div class="f"><span class="ck">Imprimir el ticket</span><i></i><span class="bt" style="height:48px">Volver al ticket</span><span class="go">{boton}</span></div></div></div>'
Q = "<b>✓ Factura C por %s</b>"
html = "".join([
 ven("1 · Todo en un medio", band("A cobrar", "$6.800") + med("Efectivo") + ef("10.000") + '<div class="x">Vuelto<b>$3.200</b></div>' + FAC, "Cobrar"),
 ven("2 · No alcanza: se elige otro medio acá mismo", band("A cobrar", "$6.800") + med("Efectivo") + ef("5.000") + '<div class="w">Faltan $1.800: tocá otro medio para el resto</div>', "Falta $1.800"),
 ven("3 · Mismo lugar, con el efectivo ya anotado", band("Falta cobrar", "$1.800", "Total $6.800") + '<div class="p"><div><span>Efectivo</span><b>$5.000</b><button>✕</button></div></div>' + med("QR") + cta("1.800", "Mercado Pago del local") + Q % "$1.800", "Cobrar $1.800 con QR"),
 ven("4 · Tres medios: el QR ya entró", band("Falta cobrar", "$800", "Total $6.800") + '<div class="p"><div><span>Efectivo</span><b>$5.000</b><button>✕</button></div><div><span>QR</span><b>$1.000</b><span class="ok">✓ Cobrado</span></div></div>' + med("Transferencia") + cta("800", "Mercado Pago del local") + Q % "$800", "Esperar transferencia"),
])
open(os.path.join(A, "cobro-una-sola-pantalla.html"), "w").write(f'<!doctype html><meta charset="utf-8"><title>Cobro en una sola pantalla</title><style>{CSS}</style><div class="g">{html}</div>')
