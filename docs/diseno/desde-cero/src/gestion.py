"""Piezas comunes de las pantallas de gestión. 1920×1080 (1536×864 al 125 %)."""
from common import *
from a import NAVY, NAVY2, BG, SURF, LINE, INK, INK2, YEL, RED, GREEN, RUB, btn, field, rail, header, chip
from sistema import aviso, AMB, BORDE, SEL, INFO
from caja import NUEVO, ROW, SP, radio, pin_row, err, nota, big, seg, modal, quick_row, ibtn

W, H, Z = 1536, 864, 1.25
NW = "white-space: nowrap; overflow: hidden; text-overflow: ellipsis"


def tabs(items, sel, right=""):
    out = ""
    for i, t in enumerate(items):
        st = f"border-bottom: 3px solid {NAVY}; font-weight: 700; color: {INK}" if i == sel else f"border-bottom: 3px solid transparent; font-weight: 500; color: {INK2}"
        out += f'<a href="#" style="height: 52px; display: flex; align-items: center; font-size: 13.5px; text-decoration: none; white-space: nowrap; {st}">{t}</a>'
    return f'<nav aria-label="Secciones" style="display: flex; gap: 18px; margin-left: 8px">{out}</nav>{SP}{right}'


def G(titulo, zona, active, tabs_html, content, modal_html=None, quien="Carlos · Dueño", col=False):
    r = rail(active, W, "Dueño" in quien).replace("Ana · Cajero", quien).replace("Turno desde las 08:02", "Turno de Ana desde las 08:02" if "Dueño" in quien else "Turno desde las 08:02")
    tapa = f'<div style="position: absolute; inset: 0; background: rgba(20, 32, 46, .55); display: flex; align-items: center; justify-content: center; gap: 24px">{modal_html}</div>' if modal_html else ""
    body = (f'{r}<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; position: relative">{header(active, tabs_html)}'
            f'<div style="flex: 1; min-height: 0; display: flex; {"flex-direction: column; " if col else ""}gap: 12px; padding: 12px">{content}</div>{tapa}</div>')
    return page(f"{zona} · {titulo} · 1920", W, body, BG, INK, h=H, zoom=Z)


def panel(inner, flex="1", w=None, pad=12, title=None, right="", gap=10, extra=""):
    ws = f"flex: none; width: {w}px" if w else f"flex: {flex}; min-width: 0"
    t = f'<div style="flex: none; display: flex; align-items: center; gap: 8px; height: 44px; padding: 0 12px; border-bottom: 1px solid {LINE}"><h2 style="margin: 0; font-size: 16px; font-weight: 800; white-space: nowrap">{title}</h2>{SP}{right}</div>' if title else ""
    return (f'<section aria-label="{title or "Panel"}" style="{ws}; min-height: 0; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden; {extra}">{t}'
            f'<div style="flex: 1; min-height: 0; padding: {pad}px; display: flex; flex-direction: column; gap: {gap}px">{inner}</div></section>')


def sec(t, right=""):
    return f'<h2 style="margin: 0; height: 24px; flex: none; border-bottom: 1px solid {LINE}; color: {NAVY}; font-size: 12.5px; font-weight: 700; display: flex; align-items: center; gap: 8px">{t}{SP}{right}</h2>'


def tabla(cols, rows, sel=None, h=36, label="Tabla"):
    """cols: (título, ancho px o None = flexible, 'l'|'r'). rows: listas de celdas HTML."""
    def cell(c, v, head=False):
        t, wd, al = c
        ws = f"width: {wd}px; flex: none" if wd else "flex: 1; min-width: 0"
        return f'<span role="{"columnheader" if head else "cell"}" style="{ws}; text-align: {"right" if al == "r" else "left"}; {NW}">{v}</span>'
    hd = "".join(cell(c, c[0], True) for c in cols)
    out = f'<div role="row" style="display: flex; gap: 10px; height: 26px; align-items: center; padding: 0 12px; background: {NAVY}; color: #fff; font-size: 11.5px; font-weight: 700">{hd}</div>'
    for i, r in enumerate(rows):
        s = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}; font-weight: 700" if i == sel else ""
        out += f'<div role="row" style="display: flex; gap: 10px; height: {h}px; align-items: center; padding: 0 12px; {ROW}; {s}">' + "".join(cell(c, v) for c, v in zip(cols, r)) + '</div>'
    return f'<div role="table" aria-label="{label}" style="border: 1px solid {LINE}; border-radius: 6px; overflow: hidden; font-size: 13.5px">{out}</div>'


def kv(rows, bold_last=False):
    out = ""
    for i, r in enumerate(rows):
        last = i == len(rows) - 1
        col = f"color: {r[2]}" if len(r) > 2 else ""
        out += f'<div style="display: flex; align-items: center; gap: 8px; height: 30px; padding: 0 10px; {"" if last else ROW}; {"font-weight: 700" if (last and bold_last) else ""}"><span style="flex: 1; min-width: 0; {NW}">{r[0]}</span><b style="{col}">{r[1]}</b></div>'
    return f'<div style="border: 1px solid {LINE}; border-radius: 6px; font-size: 13.5px">{out}</div>'


def sel(label, value, flex="1", w=None):
    ws = f"width: {w}px; flex: none" if w else f"flex: {flex} 1 0; min-width: 0"
    lab = f'<span style="font-size: 12px; font-weight: 600; color: {INK2}; {NW}">{label}</span>' if label else ""
    return (f'<label style="{ws}; display: flex; flex-direction: column; gap: 3px">{lab}'
            f'<span role="combobox" aria-label="{label or value}" style="height: 34px; border: 1px solid {BORDE}; border-radius: 6px; background: {SURF}; display: flex; align-items: center; gap: 6px; padding: 0 8px 0 10px; font-weight: 500"><span style="flex: 1; min-width: 0; {NW}">{value}</span><span style="display: flex; color: {INK2}">{icon("down", 15)}</span></span></label>')


def check(t, on=False, sub=""):
    b = f'background: {NAVY}; border: 1.5px solid {NAVY}; color: #fff' if on else f'background: #fff; border: 1.5px solid {BORDE}; color: transparent'
    s = f' <span style="color: {INK2}; font-size: 12.5px">{sub}</span>' if sub else ""
    return f'<label style="display: flex; align-items: center; gap: 8px; min-height: 28px; font-size: 13.5px"><span role="checkbox" aria-checked="{"true" if on else "false"}" style="flex: none; width: 16px; height: 16px; border-radius: 4px; display: flex; align-items: center; justify-content: center; {b}">{icon("check", 12, sw=3)}</span><span>{t}{s}</span></label>'


def cb(on=False):
    b = f'background: {NAVY}; border: 1.5px solid {NAVY}; color: #fff' if on else f'background: #fff; border: 1.5px solid {BORDE}; color: transparent'
    return f'<span role="checkbox" aria-checked="{"true" if on else "false"}" style="display: inline-flex; vertical-align: middle; width: 16px; height: 16px; border-radius: 4px; align-items: center; justify-content: center; {b}">{icon("check", 12, sw=3)}</span>'


def buscar(ph, value="", foco=False, flex="1"):
    b = f"2px solid {NAVY}" if foco else f"1px solid {BORDE}"
    return f'<label style="flex: {flex}; min-width: 0; height: 36px; border: {b}; border-radius: 6px; background: #fff; display: flex; align-items: center; gap: 8px; padding: 0 10px">{icon("search", 16, INK2)}<input aria-label="{ph}" placeholder="{ph}" value="{value}" style="border: 0; outline: 0; width: 100%; min-width: 0"></label>'


def filtros(ops, s=0):
    return '<div role="group" aria-label="Filtro" style="display: flex; gap: 4px; font-size: 12.5px; font-weight: 600">' + "".join(
        f'<button type="button" aria-pressed="{"true" if i == s else "false"}" style="height: 26px; padding: 0 9px; border-radius: 13px; white-space: nowrap; {"background: " + NAVY + "; color: #fff; border: 1px solid " + NAVY if i == s else "background: #fff; color: " + INK + "; border: 1px solid " + BORDE}">{o}</button>' for i, o in enumerate(ops)) + '</div>'


def estado(t, kind="ok"):
    c, ic = {"ok": (GREEN, "check"), "at": (AMB, "alert"), "err": (RED, "alert"), "off": ("#5B6573", "off"), "t": ("#5B6573", "pause"), "info": (NAVY, "info")}[kind]
    return f'<span style="display: inline-flex; align-items: center; gap: 4px; color: {c}; font-weight: 600; font-size: 12.5px; white-space: nowrap">{icon(ic, 13)}{t}</span>'


def vacio(ic, t, d, accion=""):
    return f'<div style="flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 8px; text-align: center; color: {INK2}"><span>{icon(ic, 34)}</span><b style="font-size: 16px; color: {INK}">{t}</b><span style="font-size: 13.5px; max-width: 380px">{d}</span>{accion}</div>'


def fila(*xs, gap=8, al="flex-end"):
    return f'<div style="display: flex; gap: {gap}px; align-items: {al}">' + "".join(xs) + '</div>'
