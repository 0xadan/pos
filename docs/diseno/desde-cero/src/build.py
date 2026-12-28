"""Genera project/*.dc.html, project/canvas.json y preview/*.html."""
import json, os, re
import a, sistema
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
PROJ = os.path.join(ROOT, "project"); PREV = os.path.join(ROOT, "preview")
os.makedirs(PROJ, exist_ok=True); os.makedirs(PREV, exist_ok=True)
boards, order, notes, keep = {}, [], {}, set()
def emit(path, html, x, y, w, h, title):
    open(os.path.join(PROJ, path), "w").write(html)
    prev = re.sub(r"</?x-dc>|</?helmet>", "", html.replace('<script src="./support.js"></script>', ""))
    open(os.path.join(PREV, path.replace(".dc.html", f"-{w}.html") if not re.search(r"-\d+\.dc", path) else os.path.join(PREV, path.replace(".dc.html", ".html"))), "w").write(prev)
    boards[path] = {"x": x, "y": y, "w": w, "h": h, "title": title}; order.append(path); keep.add(path)
y = 0
notes["t_dir"] = {"x": 0, "y": y - 260, "text": "1 · Dirección elegida: azul y amarillo", "kind": "title1", "maxW": 4258}
for w in (1366, 1024):
    x = 0
    for name, fn in a.SCREENS:
        emit(f"A-{name}-{w}.dc.html", fn(w), x, y, w, 768, f"{name} · {w}×768"); x += 1366 + 80
    y += 768 + 120
y += 300
notes["t_sis"] = {"x": 0, "y": y - 260, "text": "2 · Sistema", "kind": "title1", "maxW": 4258}
x = 0
for i, (name, fn, h) in enumerate(sistema.SCREENS):
    emit(f"S{i+1}-{name.replace(' ', '-')}.dc.html", fn(1366), x, y, 1366, h, f"Sistema · {name}"); x += 1366 + 80
import caja
y += 1480 + 400
notes["t_caja"] = {"x": 0, "y": y - 260, "text": "3a · Caja", "kind": "title1", "maxW": 4258}
for gi, (gname, screens) in enumerate(caja.GRUPOS):
    notes[f"g_caja_{gi}"] = {"x": -480, "y": y, "w": 400, "text": gname}
    x = 0
    for name, fn, sizes in screens:
        for w in sizes:
            bw, bh = (1920, 1080) if w == 1536 else (w, 768)
            emit(f"C-{name}-{bw}.dc.html", fn(w), x, y, bw, bh, f"Caja · {name.replace('-', ' ')} · {bw}×{bh}"); x += bw + 80
    y += 1080 + 120
import cobro
y += 300
notes["t_cobro"] = {"x": 0, "y": y - 260, "text": "3b · Cobro · 1920×1080", "kind": "title1", "maxW": 4258}
for gi, (gname, screens) in enumerate(cobro.GRUPOS):
    notes[f"g_cobro_{gi}"] = {"x": -480, "y": y, "w": 400, "text": gname}
    x = 0
    for name, fn, sizes in screens:
        for sz in sizes:
            hh = 1080 if sz == 1920 else 768
            emit(f"K-{name}-{sz}.dc.html", fn(sz), x, y, sz, hh, f"Cobro · {name.replace('-', ' ')} · {sz}×{hh}"); x += sz + 80
    y += 1080 + 120
import cierres
y += 300
notes["t_cierres"] = {"x": 0, "y": y - 260, "text": "3c · Cierres y movimientos · 1920×1080", "kind": "title1", "maxW": 4258}
for gi, (gname, screens) in enumerate(cierres.GRUPOS):
    notes[f"g_cierres_{gi}"] = {"x": -480, "y": y, "w": 400, "text": gname}
    x = 0
    for name, fn in screens:
        emit(f"Z-{name}-1920.dc.html", fn(1920), x, y, 1920, 1080, f"Cierres · {name.replace('-', ' ')} · 1920×1080"); x += 2000
    y += 1200
import productos
y += 300
notes["t_prod"] = {"x": 0, "y": y - 260, "text": "3d · Productos, grupos, ofertas, etiquetas y carteles · 1920×1080", "kind": "title1", "maxW": 4258}
for gi, (gname, screens) in enumerate(productos.GRUPOS):
    notes[f"g_prod_{gi}"] = {"x": -480, "y": y, "w": 400, "text": gname}
    x = 0
    for name, fn in screens:
        emit(f"P-{name}-1920.dc.html", fn(1920), x, y, 1920, 1080, f"Productos · {name.replace('-', ' ')} · 1920×1080"); x += 2000
    y += 1200
import compras
y += 300
notes["t_comp"] = {"x": 0, "y": y - 260, "text": "3e · Compras, proveedores, boletas y listas con IA, reposición · 1920×1080", "kind": "title1", "maxW": 4258}
for gi, (gname, screens) in enumerate(compras.GRUPOS):
    notes[f"g_comp_{gi}"] = {"x": -480, "y": y, "w": 400, "text": gname}
    x = 0
    for name, fn in screens:
        emit(f"Q-{name}-1920.dc.html", fn(1920), x, y, 1920, 1080, f"Compras · {name.replace('-', ' ')} · 1920×1080"); x += 2000
    y += 1200
import clientes
y += 300
notes["t_cli"] = {"x": 0, "y": y - 260, "text": "3f · Clientes y cuenta corriente · 1920×1080", "kind": "title1", "maxW": 4258}
for gi, (gname, screens) in enumerate(clientes.GRUPOS):
    notes[f"g_cli_{gi}"] = {"x": -480, "y": y, "w": 400, "text": gname}
    x = 0
    for name, fn in screens:
        emit(f"L-{name}-1920.dc.html", fn(1920), x, y, 1920, 1080, f"Clientes · {name.replace('-', ' ')} · 1920×1080"); x += 2000
    y += 1200
import informes
y += 300
notes["t_inf"] = {"x": 0, "y": y - 260, "text": "3g · Hoy, facturas, cobros recibidos, conciliación e informes · 1920×1080", "kind": "title1", "maxW": 4258}
for gi, (gname, screens) in enumerate(informes.GRUPOS):
    notes[f"g_inf_{gi}"] = {"x": -480, "y": y, "w": 400, "text": gname}
    x = 0
    for name, fn in screens:
        emit(f"I-{name}-1920.dc.html", fn(1920), x, y, 1920, 1080, f"Informes · {name.replace('-', ' ')} · 1920×1080"); x += 2000
    y += 1200
import config
y += 300
notes["t_cfg"] = {"x": 0, "y": y - 260, "text": "3h · Asistente, configuración y primer arranque · 1920×1080", "kind": "title1", "maxW": 4258}
for gi, (gname, screens) in enumerate(config.GRUPOS):
    notes[f"g_cfg_{gi}"] = {"x": -480, "y": y, "w": 400, "text": gname}
    x = 0
    for name, fn in screens:
        emit(f"H-{name}-1920.dc.html", fn(1920), x, y, 1920, 1080, f"Sistema · {name.replace('-', ' ')} · 1920×1080"); x += 2000
    y += 1200
import faltantes
y += 300
notes["t_fal"] = {"x": 0, "y": y - 260, "text": "4 · Lo que faltaba para cubrir todos los requisitos · 1920×1080", "kind": "title1", "maxW": 4258}
for gi, (gname, screens) in enumerate(faltantes.GRUPOS):
    notes[f"g_fal_{gi}"] = {"x": -480, "y": y, "w": 400, "text": gname}
    x = 0
    for name, fn in screens:
        emit(f"F-{name}-1920.dc.html", fn(1920), x, y, 1920, 1080, f"Faltantes · {name.replace('-', ' ')} · 1920×1080"); x += 2000
    y += 1200
canvas = {"v": 3, "createdOnFiles": {"v": 1, "at": "2026-12-22T20:00:00Z"}, "title": "POS desde cero", "launch": {"view": "canvas"},
          "pages": [], "boards": boards, "order": order, "notes": notes, "designSystems": []}
json.dump(canvas, open(os.path.join(PROJ, "canvas.json"), "w"), ensure_ascii=False, indent=1)
gone = [f for f in os.listdir(PROJ) if f.endswith(".dc.html") and f not in keep]
for f in gone: os.remove(os.path.join(PROJ, f))
print(len(order), "artboards; quitar:", json.dumps(["project/" + f for f in sorted(gone)]))
