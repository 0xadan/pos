#!/usr/bin/env python3
"""Arma el lienzo de Claude Design «POS en el celular» a partir de las láminas.

Uso: python3 generar.py <04.dom> <04b.dom> <04c.dom>
Los .dom salen de: chromium --headless --dump-dom file://…/04-pantallas.html
Escribe project/canvas.json, project/sistema.css y un .dc.html por pantalla.
"""
import json, os, re, sys, unicodedata, datetime

AQUI = os.path.dirname(os.path.abspath(__file__))
PROY = os.path.join(AQUI, 'project')
W, H, PASO_X, POR_FILA = 390, 844, 470, 6

def slug(t):
    t = unicodedata.normalize('NFD', t).encode('ascii', 'ignore').decode()
    return re.sub(r'[^A-Za-z0-9]+', '-', t).strip('-')[:60] or 'pantalla'

def pantallas(dom):
    """Devuelve [(sección, título, html de .app, ancha)] en orden de documento."""
    out, seccion = [], ''
    dom = re.sub(r'<script\b.*?</script>', '', dom, flags=re.S)
    for m in re.finditer(r'<h2 id="(?!h-)[^"]+"[^>]*>([^<]*)|<article class="lamina( ancha)?">(.*?)</article>', dom, re.S):
        if m.group(1) is not None:
            seccion = m.group(1).strip(); continue
        cuerpo = m.group(3)
        titulo = re.search(r'<h3>(.*?)</h3>', cuerpo, re.S).group(1)
        i = cuerpo.index('<div class="app"'); j = cuerpo.rindex('<dl>')
        app = cuerpo[i:cuerpo.rindex('</div>', 0, j)]
        app = app[app.index('>') + 1:]
        app = re.sub(r'<div class="sis[^"]*" aria-hidden="true">.*?</div>', '', app, flags=re.S)
        assert '{{' not in app
        out.append((seccion, re.sub(r'<[^>]+>', '', titulo).replace('&amp;', '&'), app, bool(m.group(2))))
    return out

PLANTILLA = '''<!doctype html>
<html lang="es-AR">
<head>
<meta charset="utf-8">
<title>%(titulo)s</title>
<script src="./support.js"></script>
<link rel="stylesheet" href="./sistema.css">
</head>
<body>
<x-dc>
<helmet>
<link href="https://fonts.googleapis.com/css2?family=Inter:wght@100..900&display=swap" rel="stylesheet">
<style>
body{margin:0}
.hoja,.aviso{animation:none}
</style>
</helmet>
<div class="app" data-tema="{{tema}}" style="width: %(w)dpx; height: %(h)dpx%(extra)s">%(app)s</div>
</x-dc>
<script type="text/x-dc" data-dc-script data-props='{"tema":{"editor":"enum","options":["claro","oscuro"],"default":"claro"},"$preview":{"width":%(w)d,"height":%(h)d}}'>
class Component extends DCLogic {
renderVals() {
return { tema: this.props.tema ?? 'claro' };
}
}
</script>
</body>
</html>
'''

def main():
    todas = []
    for ruta in sys.argv[1:]:
        nuevas = pantallas(open(ruta, encoding='utf-8').read())
        # Una lámina corregida en una tanda posterior reemplaza a la del mismo título, en su lugar.
        for x in nuevas:
            i = next((k for k, v in enumerate(todas) if v[1] == x[1]), None)
            if i is None: todas.append(x)
            else: todas[i] = (todas[i][0],) + x[1:]
    os.makedirs(PROY, exist_ok=True)
    for f in os.listdir(PROY):
        if f.endswith('.dc.html'): os.remove(os.path.join(PROY, f))
    css = open(os.path.join(AQUI, '..', 'sistema.css'), encoding='utf-8').read()
    css = re.sub(r"@font-face \{.*?\}\n", '', css, count=1, flags=re.S)
    open(os.path.join(PROY, 'sistema.css'), 'w', encoding='utf-8').write(css)

    boards, order, notes, usados = {}, [], {}, set()
    y, col, anterior, n = 0, 0, None, 0
    for seccion, titulo, app, ancha in todas:
        if seccion != anterior:
            if anterior is not None: y += H + 420
            col = 0; anterior = seccion; n += 1
            notes['s%d' % n] = {'x': 0, 'y': y - 300, 'text': seccion, 'kind': 'title1', 'maxW': POR_FILA * PASO_X - 80}
        elif col >= POR_FILA or ancha:
            y += H + 120; col = 0
        w, h = (840, 600) if ancha else (W, H)
        nombre = 'Main' if not order else slug(titulo)
        while nombre in usados: nombre += '-2'
        usados.add(nombre); ruta = nombre + '.dc.html'
        open(os.path.join(PROY, ruta), 'w', encoding='utf-8').write(PLANTILLA % {
            'titulo': titulo.replace('&', '&amp;'), 'w': w, 'h': h, 'app': app,
            'extra': '; flex-direction: row' if ancha else ''})
        boards[ruta] = {'x': col * PASO_X, 'y': y, 'w': w, 'h': h, 'title': titulo}
        order.append(ruta); col += 1
    canvas = {'v': 3, 'createdOnFiles': {'v': 1, 'at': datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')},
              'title': 'POS en el celular', 'launch': {'view': 'canvas'}, 'pages': [], 'boards': boards, 'order': order,
              'notes': notes, 'designSystems': []}
    json.dump(canvas, open(os.path.join(PROY, 'canvas.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
    print(len(order), 'pantallas,', len(notes), 'secciones')

main()
