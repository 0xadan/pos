"""Piezas comunes del generador de artboards (rediseño desde cero).

Cada pantalla es una función (w) -> html del cuerpo. build.py escribe un
.dc.html por pantalla y por ancho (1024 y 1366), con marcado literal.
"""

H = 768

# ---------------------------------------------------------------- datos
# (cant, descripcion, detalle, importe, rubro, ultimo)
TICKET = [
    ("2", "Coca-Cola 2,25 L", "$3.950 c/u", "$7.900", "Almacén"),
    ("1", "Yerba Playadito 1 kg", "$4.650 c/u", "$4.650", "Almacén"),
    ("0,285 kg", "Jamón cocido Paladini", "$14.900 el kilo", "$4.246,50", "Fiambrería"),
    ("1", "Pan lactal Fargo blanco", "$3.200 c/u", "$3.200", "Panadería"),
    ("0,640 kg", "Tomate redondo", "$2.400 el kilo", "$1.536", "Verdulería"),
    ("3", "Leche La Serenísima 1 L", "$1.850 c/u", "$5.550", "Almacén"),
    ("1", "Verdulería", "Importe libre", "$1.200", "Verdulería"),
    ("1", "Galletitas Criollitas 3 u.", "$2.350 c/u", "$2.350", "Almacén"),
]
TOTAL = "$30.632,50"
ARTICULOS = "11 artículos · 0,925 kg"
EFECTIVO = "$10.000"
TRANSF = "$20.632,50"

# (nombre, precio, rubro, codigo)
RAPIDOS = [
    ("Pan francés", "$2.800/kg", "Panadería", "PLU 201"),
    ("Jamón cocido", "$1.490/100 g", "Fiambrería", "PLU 110"),
    ("Queso cremoso", "$980/100 g", "Fiambrería", "PLU 121"),
    ("Tomate redondo", "$2.400/kg", "Verdulería", "PLU 305"),
    ("Papa negra", "$1.100/kg", "Verdulería", "PLU 301"),
    ("Banana", "$2.200/kg", "Verdulería", "PLU 320"),
    ("Salame Milán", "$18.500/kg", "Fiambrería", "PLU 132"),
    ("Facturas", "Importe libre", "Panadería", "03"),
    ("Huevos maple", "$6.900", "Almacén", "05"),
    ("Verdulería", "Importe libre", "Verdulería", "04"),
    ("Fiambres", "Importe libre", "Fiambrería", "01"),
    ("Cebolla", "$1.300/kg", "Verdulería", "PLU 303"),
    ("Mortadela", "$8.200/kg", "Fiambrería", "PLU 140"),
    ("Pan", "Importe libre", "Panadería", "02"),
    ("Queso rallado", "$16.000/kg", "Fiambrería", "PLU 125"),
    ("Bolsa de hielo", "$2.500", "Almacén", "07"),
]
TABS = ["Más usados", "Fiambrería", "Panadería", "Verdulería", "Otros"]

# lista de productos para la ficha: (nombre, detalle, precio, cambio, sel)
PRODUCTOS = [
    ("Coca-Cola 2,25 L", "Almacén · Coca-Cola · grupo Coca-Cola 2,25 L", "$3.950", "cambió hace 7 días", True),
    ("Coca-Cola Zero 2,25 L", "Almacén · Coca-Cola · grupo Coca-Cola 2,25 L", "$3.950", "cambió hace 7 días", False),
    ("Sprite 2,25 L", "Almacén · Coca-Cola · grupo Coca-Cola 2,25 L", "$3.950", "cambió hace 7 días", False),
    ("Fanta 1,5 L", "Almacén · Coca-Cola", "$2.900", "cambió hace 3 semanas", False),
    ("Yerba Playadito 1 kg", "Almacén · Playadito", "$4.650", "cambió ayer", False),
    ("Yerba Taragüí 500 g", "Almacén · Taragüí", "$2.700", "cambió hace 2 meses", False),
    ("Leche La Serenísima 1 L", "Almacén · La Serenísima", "$1.850", "cambió hoy", False),
    ("Jamón cocido Paladini", "Fiambrería · Paladini · pesable", "$14.900/kg", "cambió hace 5 días", False),
    ("Pan lactal Fargo blanco", "Panadería · Fargo", "$3.200", "cambió hace 12 días", False),
    ("Galletitas Criollitas 3 u.", "Almacén · Bagley", "$2.350", "cambió hace 9 días", False),
    ("Aceite Natura 900 ml", "Almacén · Natura", "$3.400", "cambió hace 4 semanas", False),
    ("Arroz Gallo Oro 1 kg", "Almacén · Gallo", "$2.150", "cambió hace 6 días", False),
]
HISTORIAL = [("12/10", "$3.400"), ("08/11", "$3.650"), ("15/12", "$3.950")]

NAV = ["Caja", "Hoy", "Productos", "Clientes", "Compras", "Ofertas", "Etiquetas",
       "Cobros", "Facturas", "Informes", "Asistente", "Configuración"]

# ---------------------------------------------------------------- iconos
_P = {
    "barcode": '<path d="M4 5v14M7 5v14M10 5v14M13.5 5v14M16 5v14M20 5v14"/>',
    "search": '<circle cx="11" cy="11" r="6.5"/><path d="M16 16l4.5 4.5"/>',
    "user": '<circle cx="12" cy="8" r="3.5"/><path d="M5 20c.8-3.6 3.5-5.5 7-5.5s6.2 1.9 7 5.5"/>',
    "off": '<circle cx="12" cy="12" r="8.5"/><path d="M6 18L18 6"/>',
    "drawer": '<rect x="3" y="8" width="18" height="10" rx="1.5"/><path d="M9 13h6M6 8V5h12v3"/>',
    "pause": '<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/>',
    "check": '<path d="M5 12.5l4.5 4.5L19 7.5"/>',
    "alert": '<path d="M12 4l9 15.5H3L12 4z"/><path d="M12 10v4.5M12 17.2v.3"/>',
    "x": '<path d="M6 6l12 12M18 6L6 18"/>',
    "plus": '<path d="M12 5v14M5 12h14"/>',
    "minus": '<path d="M5 12h14"/>',
    "dots": '<circle cx="6" cy="12" r="1.2"/><circle cx="12" cy="12" r="1.2"/><circle cx="18" cy="12" r="1.2"/>',
    "tag": '<path d="M4 4h7.5L20 12.5 12.5 20 4 11.5V4z"/><circle cx="8.2" cy="8.2" r="1.3"/>',
    "percent": '<path d="M6 18L18 6"/><circle cx="7.5" cy="7.5" r="2.2"/><circle cx="16.5" cy="16.5" r="2.2"/>',
    "keyboard": '<rect x="3" y="6.5" width="18" height="11" rx="2"/><path d="M7 10.5h.1M10.3 10.5h.1M13.6 10.5h.1M17 10.5h.1M8 14h8"/>',
    "cash": '<rect x="3" y="6.5" width="18" height="11" rx="1.5"/><circle cx="12" cy="12" r="2.6"/>',
    "transfer": '<path d="M4 9h15l-3.5-3.5M20 15H5l3.5 3.5"/>',
    "qr": '<rect x="4" y="4" width="6" height="6"/><rect x="14" y="4" width="6" height="6"/><rect x="4" y="14" width="6" height="6"/><path d="M14 14h2.5v2.5H14zM18 18h2v2h-2zM18 14h2"/>',
    "card": '<rect x="3" y="6" width="18" height="12" rx="2"/><path d="M3 10h18M7 14.5h4"/>',
    "book": '<path d="M5 4.5h11a3 3 0 013 3V20H8a3 3 0 01-3-3V4.5z"/><path d="M9 9h6M9 12.5h6"/>',
    "printer": '<path d="M7 9V4.5h10V9"/><rect x="4" y="9" width="16" height="7.5" rx="1.5"/><path d="M7.5 14h9v5.5h-9z"/>',
    "chevron": '<path d="M9 6l6 6-6 6"/>',
    "down": '<path d="M6 9l6 6 6-6"/>',
    "bell": '<path d="M6 16.5V11a6 6 0 0112 0v5.5l1.5 2h-15l1.5-2z"/><path d="M10 20.5h4"/>',
    "note": '<path d="M5 4.5h14v10l-5 5H5v-15z"/><path d="M14 19.5v-5h5"/>',
    "image": '<rect x="4" y="5" width="16" height="14" rx="1.5"/><circle cx="9" cy="10" r="1.6"/><path d="M4.5 17l4.5-4 3.5 3 2.5-2 4.5 4"/>',
    "lock": '<rect x="5.5" y="10.5" width="13" height="9" rx="1.5"/><path d="M8.5 10.5V8a3.5 3.5 0 017 0v2.5"/>',
    "wifi": '<path d="M4 10a12 12 0 0116 0M7 13.5a7.5 7.5 0 0110 0M10 17a3.2 3.2 0 014 0"/>',
    "group": '<rect x="4" y="5" width="7" height="7" rx="1"/><rect x="13" y="5" width="7" height="7" rx="1"/><rect x="8.5" y="14" width="7" height="6" rx="1"/>',
    "info": '<circle cx="12" cy="12" r="8.5"/><path d="M12 11v5.5M12 7.8v.3"/>',
}


def icon(name, size=16, color="currentColor", sw=1.8):
    return (f'<svg aria-hidden="true" width="{size}" height="{size}" viewBox="0 0 24 24" fill="none" '
            f'stroke="{color}" stroke-width="{sw}" stroke-linecap="round" stroke-linejoin="round" '
            f'style="flex: none; display: block">{_P[name]}</svg>')


# ---------------------------------------------------------------- pagina
_ESC = {"10": "12", "10.5": "12", "11": "12", "11.5": "12", "13": "13.5", "14": "13.5", "14.5": "16", "15": "16", "15.5": "16", "17": "16", "18": "19", "20": "19", "21": "22", "24": "26", "28": "26", "30": "32", "38": "40", "52": "54", "56": "54"}


def _escala(html):
    """F68: una sola escala de letra (12 · 12,5 · 13,5 · 16 · 19 · 22 · 26 · 32 · 40 · 44 y los números de pantalla)."""
    import re
    return re.sub(r"font-size: ([0-9.]+)px", lambda m: f"font-size: {_ESC.get(m.group(1), m.group(1))}px", html)


def page(title, w, body, bg, ink, extra_css="", h=H, zoom=1):
    body = _escala(body)
    W, HH = round(w * zoom), round(h * zoom)
    zs = f"zoom: {zoom}; " if zoom != 1 else ""
    return f"""<!doctype html>
<html lang="es">
<head>
<meta charset="utf-8">
<title>{title}</title>
<script src="./support.js"></script>
</head>
<body>
<x-dc>
<helmet>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800;900&display=swap">
<style>
body{{margin:0}}
button,input{{font:inherit;color:inherit}}
button{{cursor:pointer}}
*{{box-sizing:border-box}}
:focus-visible{{outline:2px solid #13315C;outline-offset:2px;box-shadow:0 0 0 4px #fff}}
label:focus-within>span{{border-color:#13315C;box-shadow:0 0 0 1px #13315C}}
{extra_css}
</style>
</helmet>
<div style="{zs}width: {w}px; height: {h}px; overflow: hidden; background: {bg}; color: {ink}; font-family: Inter, 'Segoe UI', system-ui, sans-serif; font-size: 14px; line-height: 1.35; font-variant-numeric: tabular-nums; display: flex">
{body}
</div>
</x-dc>
<script type="text/x-dc" data-dc-script data-props='{{"$preview":{{"width":{W},"height":{HH}}}}}'>
class Component extends DCLogic {{
renderVals() {{
return {{}};
}}
}}
</script>
</body>
</html>
"""


# ---------------------------------------------------------------- kit por tema
def kit(pri, pri_ink, surf, ink, ink2, line, red, radius=6):
    """Devuelve (btn, field) con los colores de una dirección."""
    def btn(text, kind="sec", ic=None, h=34, extra=""):
        st = {
            "pri": f"background: {pri}; color: {pri_ink}; border: 1px solid {pri}",
            "sec": f"background: {surf}; color: {ink}; border: 1px solid {line}",
            "ghost": f"background: transparent; color: {ink}; border: 1px solid transparent",
            "danger": f"background: {surf}; color: {red}; border: 1px solid {line}",
        }[kind]
        i = icon(ic, 16) if ic else ""
        return (f'<button type="button" style="height: {h}px; padding: 0 11px; border-radius: {radius}px; font-weight: 600; font-size: 13px; '
                f'display: flex; align-items: center; gap: 6px; white-space: nowrap; {st}; {extra}">{i}{text}</button>')

    def field(label, value, flex="1", suffix="", w=None, fid="f", h=32):
        wst = f"width: {w}px; flex: none" if w else f"flex: {flex} 1 0; min-width: 0"
        suf = f'<span style="color: {ink2}; font-size: 12px; white-space: nowrap">{suffix}</span>' if suffix else ""
        lab = (f'<span style="font-size: 11.5px; font-weight: 600; color: {ink2}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">{label}</span>' if label else "")
        aria = "" if label else ' aria-label="Dato"'
        return (f'<label style="{wst}; display: flex; flex-direction: column; gap: 2px">{lab}'
                f'<span style="height: {h}px; border: 1px solid {line}; border-radius: {radius}px; background: {surf}; display: flex; align-items: center; gap: 6px; padding: 0 9px">'
                f'<input id="{fid}"{aria} value="{value}" style="border: 0; outline: 0; background: transparent; width: 100%; min-width: 0; font-weight: 500">{suf}</span></label>')
    return btn, field
