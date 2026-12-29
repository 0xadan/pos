"""Configuración › Dispositivos (T-AND1-01, RF-23), a 1920 y 1366.

Aprobadas por el Dueño el 2026-12-29, con el pedido de menos texto y nada repetido (ya aplicado).

Uso: python3 -B gen.py   (escribe project/H-Dispositivos-*.dc.html)
Usa las piezas del lienzo (../src) sin tocarlas. Ver: make lienzo LIENZO=<esta carpeta> PANTALLAS="…".
"""
import os, random, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(AQUI, "..", "src"))
from gestion import *  # noqa: E402  piezas del lienzo
from caja import anot  # noqa: E402

SECS = ["Local y equipos", "Caja y teclas", "Fiado, precios y stock", "Cuentas de cobro", "Facturación y tope", "Usuarios y PIN", "Dispositivos", "Copias de seguridad", "Asistente e IA", "Diagnóstico"]
MARCA = {3: ("1", "err"), 4: ("1", "at"), 7: ("1", "at")}
ROJO_LLENO = f"background: {RED}; color: #fff; border: 1px solid {RED}"
APAGADO = f"background: {BG}; color: {INK2}; border: 1px dashed {BORDE}"
DIRECCION = "caja.elmolino.ts.net"


def subnav(i, marca=None):
    m_ = dict(MARCA); m_.update(marca or {})
    out = ""
    for k, t in enumerate(SECS):
        st = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}; font-weight: 700" if k == i else "font-weight: 500"
        m = estado(*m_[k]) if k in m_ else ""
        out += f'<a href="#" style="display: flex; align-items: center; gap: 8px; height: 38px; padding: 0 12px; border-radius: 6px; font-size: 13.5px; color: {INK}; text-decoration: none; {st}"><span style="flex: 1; {NW}">{t}</span>{m}</a>'
    return panel(f'<nav aria-label="Configuración" style="display: flex; flex-direction: column; gap: 2px">{out}</nav>{SP}' + nota("Guardar cualquier cambio pide el PIN del Dueño y queda registrado."), w=230, pad=8)


def marco(w, titulo, content, modal_html=None, marca=None):
    """Igual que gestion.G + config.C, con el ancho como dato: 1920 (1536 al 125 %) o 1366."""
    lw, lh, z = (1536, 864, 1.25) if w == 1920 else (1366, 768, 1)
    r = rail("Configuración", lw, True).replace("Ana · Cajero", "Carlos · Dueño").replace("Turno desde las 08:02", "Turno de Ana desde las 08:02")
    tapa = f'<div style="position: absolute; inset: 0; background: rgba(20, 32, 46, .55); display: flex; align-items: center; justify-content: center">{modal_html}</div>' if modal_html else ""
    body = (f'{r}<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; position: relative">{header("Configuración", SP)}'
            f'<div style="flex: 1; min-height: 0; display: flex; gap: 12px; padding: 12px">{subnav(6, marca)}{content}</div>{tapa}</div>')
    return page(f"Configuración · {titulo} · {w}", lw, body, BG, INK, h=lh, zoom=z)


def col(*xs, flex="1", w=None):
    ws = f"flex: none; width: {w}px" if w else f"flex: {flex}; min-width: 0"
    return f'<div style="{ws}; min-height: 0; display: flex; flex-direction: column; gap: 12px">{"".join(xs)}</div>'


def qr(lado=168, gris=False):
    """QR de muestra (no se lee): 29 × 29 cuadros con las tres esquinas de un QR real."""
    n, rnd = 29, random.Random(23)
    g = [[rnd.random() < .48 for _ in range(n)] for _ in range(n)]
    def marca(x0, y0):
        for y in range(-1, 8):
            for x in range(-1, 8):
                if 0 <= x0 + x < n and 0 <= y0 + y < n:
                    g[y0 + y][x0 + x] = (0 <= x <= 6 and 0 <= y <= 6) and (x in (0, 6) or y in (0, 6) or (2 <= x <= 4 and 2 <= y <= 4))
    marca(0, 0); marca(n - 7, 0); marca(0, n - 7)
    for i in range(8, n - 8):
        g[6][i] = g[i][6] = i % 2 == 0
    for y in range(-2, 3):
        for x in range(-2, 3):
            g[22 + y][22 + x] = max(abs(x), abs(y)) != 1
    d = "".join(f"M{x} {y}h1v1h-1z" for y in range(n) for x in range(n) if g[y][x])
    return (f'<svg role="img" aria-label="Código QR para vincular" width="{lado}" height="{lado}" viewBox="-2 -2 {n + 4} {n + 4}" shape-rendering="crispEdges" style="flex: none; display: block; background: #fff; border: 1px solid {LINE}; border-radius: 6px">'
            f'<path d="{d}" fill="{BORDE if gris else INK}"/></svg>')


FILAS = [("Caja PC", "Esta computadora", "03/03/2025", "Ahora", None),
         ("Celular de Carlos", "Celular", "12/12", "Hoy 17:32", True),
         ("Celular de Ana", "Celular", "20/12", "Ayer 19:40", True)]
NUEVA = ("Celular de Marta", "Celular", "Hoy 17:48", "Hoy 17:48", True)


def lista(filas, elegida=None, vacia=False, apagado=False):
    def acc(a):
        if a is None: return f'<span style="font-size: 12.5px; color: {INK2}">No se da de baja</span>'
        return f'<span style="display: inline-flex">{btn("Dar de baja", "danger", None, 28)}</span>'
    def nom(n, q, a):
        return f"<b>{n}</b>" if a else f'{n} <span style="color: {INK2}; font-size: 12.5px">· {q.lower()}</span>'
    t = tabla([("Dispositivo", None, "l"), ("Vinculado", 86, "l"), ("Último uso", 92, "l"), ("", 112, "r")],
              [[nom(n, q, a), v, u, acc(a)] for n, q, v, u, a in filas], elegida, 44, "Dispositivos")
    v = btn("Vincular un celular", "pri", "plus", 34, APAGADO if apagado else "")
    if apagado:
        v = v.replace('<button type="button"', '<button type="button" disabled aria-disabled="true"')
    if vacia:
        return t, (f'<div style="flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; color: {INK2}"><span>{icon("info", 34)}</span>'
                   f'<b style="font-size: 16px; color: {INK}">Todavía no hay celulares vinculados</b>{v}</div>')
    return t, fila(v)


def acceso(est="listo"):
    if est == "listo":
        c = aviso("ok", "Los celulares pueden entrar.", f'Dirección: <b style="color: {INK}">{DIRECCION}</b>')
    elif est == "sin_configurar":
        pasos = "".join(f"<li>{t}</li>" for t in ("Instalá Tailscale en esta PC y entrá con la cuenta del local.", "Corré el preparador que indica la guía de instalación.", "Volvé acá: el aviso se va solo."))
        c = aviso("at", "Falta configurar el acceso desde celulares.", "Hasta entonces no se puede vincular ninguno.") + f'<ol style="margin: 0; padding-left: 20px; font-size: 13.5px; line-height: 1.7">{pasos}</ol>'
    else:
        c = aviso("err", "El acceso desde celulares no está andando.", "La caja sigue vendiendo igual.", "Ir a Diagnóstico")
    return panel(c, title="Acceso desde celulares", flex="none")


def pantalla(w, titulo, filas=FILAS, elegida=None, modal_html=None, vacia=False, est="listo", extra=""):
    t, pie = lista(filas, elegida, vacia, est != "listo")
    cuerpo = col(acceso(est), panel(t + pie + extra, title="Qué está vinculado"))
    return marco(w, titulo, cuerpo, modal_html)


def con_datos(w):
    return pantalla(w, "Dispositivos")


def sin_celulares(w):
    return pantalla(w, "Dispositivos sin celulares", FILAS[:1], vacia=True)


def falta_configurar(w):
    n = anot("Vale igual si falta instalar Tailscale o correr el preparador. «Vincular un celular» queda apagado. Los celulares ya vinculados siguen en la lista.")
    return pantalla(w, "Dispositivos falta configurar", FILAS[:1], est="sin_configurar", extra=n)


def con_problema(w):
    n = anot("El acceso estaba preparado y dejó de andar. «Vincular un celular» queda apagado; dar de baja sigue andando. Cuando se arregla, el aviso se va solo.")
    return pantalla(w, "Dispositivos acceso con problema", FILAS, est="con_problema", extra=n)


def codigo(w):
    num = (f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">Código</div>'
           f'<div aria-label="Código 482 913" style="font-size: 54px; font-weight: 900; letter-spacing: .04em; line-height: 1.1; white-space: nowrap">482 913</div></div>')
    vence = f'<span style="display: inline-flex; align-items: center; gap: 6px; color: {INK2}; font-weight: 700; font-size: 16px; white-space: nowrap">{icon("pause", 18)}Vence en 9:42</span>'
    arriba = f'<div style="display: flex; gap: 20px; align-items: center">{qr()}<div style="display: flex; flex-direction: column; gap: 10px">{num}{vence}</div></div>'
    pasos = "".join(f"<li>{t}</li>" for t in ("Apuntá la cámara al QR.", f"Si no lo lee, entrá a <b>{DIRECCION}</b> y escribí el código.", "Ponele un nombre y tocá «Vincular»."))
    cuerpo = (arriba + sec("En el celular") + f'<ol style="margin: 0; padding-left: 20px; font-size: 13.5px; line-height: 1.7">{pasos}</ol>'
              + anot("El QR es de muestra. Para sacar un código se pide siempre el PIN del Dueño, aunque ya lo haya puesto. «Cancelar el código» y la cruz lo anulan. El último minuto se ve en ámbar con el triángulo."))
    espera = f'<span style="display: flex; align-items: center; gap: 8px; font-size: 12.5px; color: {INK2}"><span style="width: 14px; height: 14px; border: 2px solid {NAVY}; border-right-color: transparent; border-radius: 50%"></span>Esperando al celular…</span>'
    m = modal("Vincular un celular", cuerpo, espera + SP + btn("Cancelar el código", "sec"), 540)
    return pantalla(w, "Dispositivos código para vincular", modal_html=m)


def vencido(w):
    m = modal("El código venció", aviso("err", "Pasaron 10 minutos y ningún celular lo usó.", "")
              + nota("Otros avisos: «Ese código se anuló: lo escribieron mal 5 veces.» · «No se pudo armar el código. Probá de nuevo.»"), SP + btn("Cerrar", "sec") + btn("Pedir otro código", "pri"), 420)
    return pantalla(w, "Dispositivos código vencido", modal_html=m)


def vinculado(w):
    m = modal("Listo, quedó vinculado", aviso("ok", "«Celular de Marta» ya está en la lista.", ""), SP + btn("Vincular otro celular", "sec", "plus") + btn("Listo", "pri", "check"), 440)
    return pantalla(w, "Dispositivos celular vinculado", FILAS + [NUEVA], modal_html=m)


def baja(w):
    cuerpo = (f'<p style="margin: 0; font-size: 13.5px">Se corta en el momento y no se reactiva: se vincula de nuevo.</p>'
              + pin_row()
              + anot("PIN equivocado: «Ese PIN no es el del Dueño. Te quedan 3 intentos.» Si falla: «No se pudo dar de baja. Probá de nuevo.» Al terminar se avisa «Celular de Ana se dio de baja.»"))
    m = modal("Dar de baja «Celular de Ana»", cuerpo, SP + btn("Volver", "sec") + btn("Dar de baja el celular", "pri", None, 34, ROJO_LLENO), 460)
    return pantalla(w, "Dispositivos dar de baja", elegida=2, modal_html=m)


LAMINAS = [("Dispositivos", con_datos), ("Dispositivos-codigo", codigo), ("Dispositivos-codigo-vencido", vencido), ("Dispositivos-vinculado", vinculado),
           ("Dispositivos-baja", baja), ("Dispositivos-sin-celulares", sin_celulares), ("Dispositivos-falta-configurar", falta_configurar), ("Dispositivos-con-problema", con_problema)]

if __name__ == "__main__":
    os.makedirs(os.path.join(AQUI, "project"), exist_ok=True)
    for nombre, fn in LAMINAS:
        for w in (1920, 1366):
            html = fn(w).replace("</title>", " · aprobada por el Dueño el 2026-12-29</title>", 1)
            open(os.path.join(AQUI, "project", f"H-{nombre}-{w}.dc.html"), "w", encoding="utf-8").write(html)
    print(len(LAMINAS) * 2, "láminas")
