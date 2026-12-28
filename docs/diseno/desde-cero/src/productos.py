"""Tanda 3d · Productos, grupos de precio, ofertas, etiquetas y carteles."""
from gestion import *

TP = ["Productos · 1.248", "Grupos de precio · 14", "Aumentar precios", "Categorías y rubros", "Genéricos", "Sinónimos", "Balanza e importar"]
TO = ["Ofertas", "Ideas: se llevan juntos"]
TE = ["Etiquetas · 6", "Carteles · 2", "Mis modelos"]
RU = lambda n: "Fiambrería" if "Fiamb" in n else "Panadería" if "Panad" in n else "Verdulería" if "Verdu" in n else "Almacén"


def tp(i, right=None):
    return tabs(TP, i, right if right is not None else btn("Producto nuevo", "sec", "plus", 34))


REV = [("Sin costo", "85"), ("Precio viejo", "40"), ("Sin foto", "212"), ("Con nota de vencimiento", "9")]


def revisar():
    b = "".join(f'<a href="#" style="display: flex; align-items: center; gap: 6px; height: 26px; padding: 0 8px; border: 1px solid {BORDE}; border-radius: 6px; text-decoration: none; color: {INK}; font-size: 12.5px; font-weight: 600"><span style="flex: 1; {NW}">{t}</span><b style="color: {AMB}">{n}</b></a>' for t, n in REV)
    return f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 4px">Para revisar</div><div style="display: grid; grid-template-columns: 1fr 1fr; gap: 6px">{b}</div></div>'


def lista(sel_i=0, q="", rows=None, tipo=0, w=372, rev=True):
    rows = PRODUCTOS if rows is None else rows
    rev = rev and bool(rows)
    if rev: rows = rows[:11]
    out = ""
    for i, (n, d, p, c, _) in enumerate(rows):
        s = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}" if i == sel_i else ""
        out += (f'<a href="#" style="display: flex; align-items: center; gap: 8px; height: 48px; padding: 0 10px; text-decoration: none; color: {INK}; {ROW}; {s}">{chip(RU(d), 18)}'
                f'<span style="flex: 1; min-width: 0"><span style="display: block; font-weight: {700 if i == sel_i else 600}; {NW}">{n}</span><span style="display: block; font-size: 11.5px; color: {INK2}; {NW}">{c.capitalize()} · {d.split(" · ", 1)[1]}</span></span><b>{p}</b></a>')
    if not rows:
        out = vacio("barcode", "Ese código no está cargado.", "7790040123456 no está en ningún producto.", btn("Crear el producto", "pri", "plus", 34))
    pie = f'<div style="flex: none; display: flex; align-items: center; gap: 8px; padding: 8px 10px; border-top: 1px solid {LINE}; font-size: 12.5px; color: {INK2}">{len(rows)} de 1.248{SP}{btn("Ver más productos", "sec", None, 30)}</div>' if rows else ""
    return (f'<section aria-label="Lista de productos" style="flex: none; width: {w}px; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden">'
            f'<div style="flex: none; padding: 10px; border-bottom: 1px solid {LINE}; display: flex; flex-direction: column; gap: 8px">{fila(buscar("Buscar o escanear un producto", q, bool(q)))}'
            f'{filtros(["Todos", "Pesables", "Genéricos", "De baja"], tipo)}{fila(sel("", "Rubro"), sel("", "Marca"), sel("", "Proveedor"), gap=6)}{revisar() if rev else ""}</div>'
            f'<div style="flex: 1; min-height: 0; overflow: hidden; display: flex; flex-direction: column">{out}</div>{pie}</section>')


H5 = [("02/07", "$2.900", ""), ("20/08", "$3.150", "+8,6 %"), ("12/10", "$3.400", "+7,9 %"), ("08/11", "$3.650", "+7,4 %"), ("15/12", "$3.950", "+8,2 %")]


def hist(n=4):
    out = ""
    for i, (f, v, _) in enumerate(H5):
        out += f'<div style="flex: 1; display: flex; flex-direction: column; align-items: center; gap: 2px; font-size: 11px; color: {INK2}"><b style="color: {INK}">{v}</b><span style="width: 100%; max-width: 44px; height: {[44, 56, 68, 80, 94][i]}px; background: {NAVY if i == 4 else "#A9BBD6"}; border-radius: 3px 3px 0 0"></span>{f}</div>'
    t = tabla([("Fecha", 62, "l"), ("Precio", None, "r"), ("Cambio", 54, "r"), ("Quién", 48, "l")], [[f, f"<b>{v}</b>", c or "—", "Carlos"] for f, v, c in list(reversed(H5[1:]))[:n]], None, 30, "Cambios de precio")
    return f'<div style="display: flex; align-items: flex-end; gap: 10px; padding: 4px 6px 0">{out}</div><div style="font-size: 12.5px; color: {INK2}">Subió 36&nbsp;% desde julio · 5 cambios</div>{t}'


def precio_box(v="$3.950", sub="Cambió hace 7 días"):
    return f'<div style="background: {YEL}; color: {NAVY2}; border-radius: 6px; padding: 8px 12px; display: flex; align-items: center; gap: 10px"><div style="flex: 1"><div style="font-size: 12px; font-weight: 700">Precio de venta</div><div style="font-size: 32px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.1">{v}</div></div><span style="font-size: 12px; font-weight: 600; text-align: right">{sub}</span></div>'


def foto_box(t="Sin foto", h=210, sug=False):
    inner = f'<span style="display: flex; color: {INK2}">{icon("image", 30)}</span><span style="font-size: 12px; color: {INK2}">{t}</span>'
    return f'<div style="flex: none; height: {h}px; border: 1px {"solid " + NAVY if sug else "dashed " + BORDE}; border-radius: 6px; background: {BG}; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 4px">{inner}</div>'


def filaw(*xs):
    return '<div style="display: flex; gap: 6px; flex-wrap: wrap">' + "".join(xs) + '</div>'


def miniseg(items, on=0, label="Ver"):
    return f'<span role="group" aria-label="{label}" style="display: inline-flex; border: 1px solid {BORDE}; border-radius: 5px; overflow: hidden; font-size: 12px; font-weight: 600">' + "".join(
        f'<button type="button" aria-pressed="{"true" if i == on else "false"}" style="height: 20px; padding: 0 9px; border: 0; {"background: " + NAVY + "; color: #fff" if i == on else "background: #fff; color: " + INK}">{t}</button>' for i, t in enumerate(items)) + '</span>'


APAG = f"background: {BG}; color: {INK2}; border: 1px dashed {BORDE}"
SUCIO = f'<span style="display: inline-flex; align-items: center; gap: 5px; font-size: 12.5px; font-weight: 700; color: {AMB}; white-space: nowrap"><span style="width: 8px; height: 8px; border-radius: 50%; background: {AMB}"></span>Cambios sin guardar</span>'


def ficha(nuevo=False, pes=False, cajero=False, sucio=True, hn=4):
    col = lambda *x: '<div style="display: flex; flex-direction: column; gap: 10px; min-width: 0; min-height: 0">' + "".join(x) + '</div>'
    if nuevo:
        nom, sub, cab = "Producto nuevo", "Completá el nombre y el precio para guardarlo.", btn("Descartar", "sec", None, 34) + btn("Guardar", "pri", "check", 34)
        datos = (aviso("info", "Encontramos este código.", "Completamos nombre, marca y contenido. Revisalos.", None)
                 + fila(field("Nombre", "Mermelada Arcor durazno 454 g", fid="n")) + fila(field("Marca", "Arcor", fid="m"), field("Contenido neto", "454", suffix="g", fid="cn"))
                 + fila(sel("Categoría", "Dulces y mermeladas", flex="1.7"), sel("Proveedor", "Sin proveedor")) + fila(sel("Se vende", "Por unidad"), field("Referencia", "", fid="rf")))
        cods = (fila(field("Código principal", "7790040123456", flex="2", fid="c1"), field("Unidades", "1", fid="u1"), field("Precio pack", "", fid="p1")) + fila(btn("Agregar código o pack", "sec", "plus", 32))
                + sec("Stock y vencimiento") + fila(field("Stock inicial", "24", suffix="u.", fid="st"), field("Avisar cuando queden", "6", suffix="u.", fid="sm"), field("Nota de vencimiento", "", flex="1.6", fid="nv"))
                + f'<div style="font-size: 12px; color: {INK2}; line-height: 1.35">La categoría controla el stock. Al guardar con stock inicial se pide el PIN del Dueño.</div>')
        pre = (precio_box("$2.650", "Calculado: costo + margen") + fila(field("Costo", "1.600", suffix="$", fid="co", flex="0.9"), sel("Impuestos", "+ IVA 21 %", flex="1.5"), field("Margen", "35", suffix="%", fid="mg", flex="0.8"))
               + f'<div style="font-size: 13px"><b>Costo final $1.936 · Ganás $714 (36,9 %)</b><br><span style="color: {INK2}; font-size: 12px">Pediste 35 %: daba $2.613,60 y se redondea hacia arriba a $50.</span></div>'
               + sec("Cómo sale el precio") + kv([("Costo", "$1.600"), ("IVA 21 %", "+ $336"), ("Costo final", "$1.936"), ("Margen 35 %", "+ $677,60"), ("Redondeo hacia arriba a $50", "+ $36,40"), ("Precio de venta", "$2.650")], True)
               + sec("Grupo de precio") + fila(sel("", "Sin grupo"), btn("Crear grupo", "sec", "plus", 34)) + nota("En un grupo, el precio y el costo son los del grupo."))
        tercera = (sec("Foto") + foto_box("Foto sugerida · Open Food Facts", 170, True) + filaw(btn("Usar esta foto", "sec", None, 32), btn("Subir", "sec", None, 32), btn("Cámara", "sec", None, 32))
                   + nota("La foto sugerida se guarda con el nombre de quien la subió a Open Food Facts.")
                   + sec("Así sale la etiqueta") + f'<div style="display: flex; justify-content: center; background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 12px">{etiqueta_prev("Mermelada Arcor durazno 454 g", "$2.650", "$5.837 por kilo", 230, "7790040123456")}</div>' + check("Imprimir la etiqueta al guardar", True) + nota("Mientras busca el código: «Buscando los datos del código…» (hasta 5 segundos). Si no hay nada: «No encontramos datos. Cargalos a mano.»"))
        rub = "Almacén"
    else:
        nom, sub = "Coca-Cola 2,25 L", "Almacén · Gaseosas · Coca-Cola · 2.250 ml"
        cab = btn("Etiqueta", "sec", "printer", 34) + (btn("Guardar la nota", "pri", "check", 34) if cajero else (SUCIO if sucio else "") + btn("Guardar", "pri", "check", 34, "" if sucio else APAG))
        datos = (fila(field("Nombre", "Coca-Cola 2,25 L", fid="n")) + fila(field("Marca", "Coca-Cola", fid="m"), field("Contenido neto", "2250", suffix="ml", fid="cn"))
                 + fila(sel("Categoría", "Gaseosas y aguas"), sel("Proveedor", "Distribuidora Sur")) + fila(sel("Se vende", "Por unidad"), field("Referencia", "1042", fid="rf")))
        cods = (fila(field("Código principal", "7790895000997", flex="2", fid="c1"), field("Unidades", "1", fid="u1"), field("Precio pack", "", fid="p1"))
                + fila(field("Otro código o pack", "7790895001000", flex="2", fid="c2"), field("Unidades", "6", fid="u2"), field("Precio pack", "22.500", fid="p2")) + fila(btn("Agregar código o pack", "sec", "plus", 32))
                + sec("Stock y vencimiento", btn("Se controla el stock · Cambiar", "sec", None, 22, "font-size: 12px; padding: 0 8px")) + fila(field("Stock", "18", suffix="u.", fid="st", w=110), btn("Ajustar", "sec", None, 34), field("Nota de vencimiento", "Vence 02/2027", flex="2.2", fid="nv"))
                + ("" if cajero else fila(field("Avisar cuando queden", "6", suffix="u.", fid="sm", w=160), f'<span style="flex: 1; font-size: 12px; color: {INK2}; line-height: 1.35">Con 6 o menos entra en Reposición, aunque no se haya vendido. Vacío: no avisa.</span>', al="flex-end")))
        pre = (precio_box() + f'<div style="display: flex; gap: 8px; align-items: flex-start; padding: 8px 10px; border: 1px solid #C9D6EA; background: {INFO}; border-radius: 6px; font-size: 12.5px">{icon("group", 17, NAVY)}<span><b>Precio del grupo «Coca-Cola 2,25 L».</b> Cambiarlo cambia los 3 productos. <a href="#" style="color: {NAVY}; font-weight: 600">Ver grupo</a></span></div>'
               + ("" if cajero else fila(field("Costo", "2.480", suffix="$", fid="co", flex="0.9"), sel("Impuestos", "+ IVA 21 %", flex="1.5"), field("Margen", "30", suffix="%", fid="mg", flex="0.8"))
               + f'<div style="font-size: 13px"><b>Costo $3.000,80 · Ganás $949,20 (31,6 %)</b><br><span style="color: {INK2}; font-size: 12px">El precio calculado se redondea hacia arriba a $50.</span></div>')
               + sec("Historial", miniseg(["Precio", "Costo"])) + hist(hn))
        tercera = (sec("Foto") + foto_box("Coca-Cola 2,25 L", 210) + filaw(btn("Cambiar", "sec", None, 32), btn("Quitar fondo", "sec", None, 32), btn("Quitar la foto", "sec", None, 32))
                   + sec("Ventas y compras") + kv([("Vendido este mes", "142 u."), ("Última compra", "15/12"), ("Oferta vigente", "$3.500 hasta el 31/12")]) + fila(btn("Ver la oferta", "sec", None, 32)) + ("" if cajero else f'<div style="margin-top: auto; display: flex; align-items: center; gap: 10px; border-top: 1px solid {LINE}; padding-top: 8px"><span style="flex: 1"></span>{btn("Dar de baja el producto", "danger", None, 32)}</div>'))
        rub = "Almacén"
    if pes:
        nom, sub, rub = "Jamón cocido Paladini", "Fiambrería · Fiambres · Paladini · se vende por peso", "Fiambrería"
    return (f'<section aria-label="Ficha" style="flex: 1; min-width: 0; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden">'
            f'<div style="flex: none; display: flex; align-items: center; gap: 12px; padding: 8px 14px; border-bottom: 1px solid {LINE}"><div style="flex: 1; min-width: 0"><div style="font-size: 20px; font-weight: 800; letter-spacing: -0.01em; line-height: 1.15">{nom}</div>'
            f'<div style="display: flex; align-items: center; gap: 6px; font-size: 12.5px; color: {INK2}">{chip(rub, 16)}<span style="{NW}">{sub}</span></div></div>{cab}</div>'
            f'<div style="flex: 1; min-height: 0; display: grid; grid-template-columns: minmax(0, 1.1fr) minmax(0, 1fr) minmax(0, .9fr); gap: 14px; padding: 12px 14px">{col(sec("Datos"), datos, sec("Códigos de barras"), cods)}{col(sec("Precio"), pre)}{col(tercera)}</div></section>')


def productos(_): return G("Lista y ficha", "Productos", "Productos", tp(0), lista() + ficha())
def producto_nuevo(_): return G("Producto nuevo", "Productos", "Productos", tp(0), lista(-1) + ficha(True))
def sin_codigo(_):
    return G("Código sin cargar", "Productos", "Productos", tp(0), lista(-1, "7790040123456", []) + panel(vacio("search", "Elegí un producto de la lista", "O escaneá un código: si existe se abre, y si no, te ofrece crearlo.")))


def cajero(_):
    c = (aviso("info", "Estás como cajero: podés ver los productos, cambiar la nota de vencimiento e imprimir la etiqueta.", "Para cambiar precios entrá como Dueño.", "Cambiar de usuario"))
    return G("Vista del cajero", "Productos", "Productos", tabs(TP[:1] + TP[3:4], 0), f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{c}<div style="flex: 1; min-height: 0; display: flex; gap: 12px">{lista(rev=False)}{ficha(cajero=True)}</div></div>', quien="Ana · Cajero")


def salir_sin_guardar(_):
    m = modal("Hay cambios sin guardar", f'<span style="font-size: 14px">Cambiaste el <b>precio</b> y la <b>nota de vencimiento</b> de Coca-Cola 2,25 L y todavía no los guardaste.</span>'
              + kv([("Precio de venta", "$3.950 → $4.200"), ("Nota de vencimiento", "Vence 02/2027 → Vence 05/2027")])
              + nota("Sale al elegir otro producto, cambiar de sección o cerrar con cambios pendientes. Vale igual en clientes, ofertas, proveedores y cuentas de cobro. Sin cambios, «Guardar» se ve apagado y no pregunta nada."),
              btn("Descartar los cambios", "danger") + SP + btn("Seguir editando", "sec") + btn("Guardar y salir", "pri", "check"), 520)
    return G("Salir sin guardar", "Productos", "Productos", tp(0), lista() + ficha(), m)


def cambiar_grupo(_):
    m = modal("¿Cambiar el precio del grupo?", f'<span style="font-size: 14px">Coca-Cola 2,25 L está en el grupo <b>«Coca-Cola 2,25 L»</b>. El precio nuevo vale para los 3 productos:</span>'
              + tabla([("Producto", None, "l"), ("Antes", 80, "r"), ("Después", 80, "r")], [["Coca-Cola 2,25 L", "$3.950", "<b>$4.200</b>"], ["Coca-Cola Zero 2,25 L", "$3.950", "<b>$4.200</b>"], ["Sprite 2,25 L", "$3.950", "<b>$4.200</b>"]])
              + check("Mandar las 3 etiquetas a la cola de impresión", True), btn("Sacarlo del grupo y cambiar solo este", "sec") + SP + btn("Volver", "sec") + btn("Cambiar los 3", "pri", "check"), 580)
    return G("Cambiar precio del grupo", "Productos", "Productos", tp(0), lista() + ficha(), m)


def guardado(_):
    c = aviso("at", "Se guardaron los datos y el precio, pero no la foto.", "El producto ya se puede vender. Probá subir la foto de nuevo.", "Reintentar la foto")
    return G("Guardado con un paso fallido", "Productos", "Productos", tp(0), f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{c}<div style="flex: 1; min-height: 0; display: flex; gap: 12px">{lista()}{ficha(sucio=False, hn=3)}</div></div>')


def foto(_):
    op = lambda t, d, on=False: f'<button type="button" style="display: flex; flex-direction: column; gap: 2px; text-align: left; padding: 8px 10px; border-radius: 6px; background: {SEL if on else "#fff"}; border: {"2px solid " + NAVY if on else "1px solid " + BORDE}"><b>{t}</b><span style="font-size: 12.5px; color: {INK2}">{d}</span></button>'
    m = modal("Foto del producto", f'<div style="display: flex; gap: 16px"><div style="flex: 1; display: flex; flex-direction: column; gap: 8px">{op("Subir un archivo", "JPG o PNG desde esta PC.", True)}{op("Sacar con la cámara", "Usa la cámara web.")}{op("Usar la foto sugerida", "De Open Food Facts, con su atribución.")}{op("Quitar la foto", "El producto queda sin foto.")}</div>'
              f'<div style="flex: 1; display: flex; flex-direction: column; gap: 8px">{foto_box("coca-225.jpg · 1,2 MB", 170)}{check("Quitar el fondo con IA", True, "· manda la foto a Gemini")}'
              + aviso("off", "Sin internet no se puede quitar el fondo.", "La foto se guarda igual.") + '</div></div>'
              + nota("Con la IA apagada, «Quitar el fondo» se ve gris: «Prendé la IA en Configuración para usarlo.»"), SP + btn("Volver", "sec") + btn("Guardar la foto", "pri", "check"), 620)
    return G("Foto", "Productos", "Productos", tp(0), lista() + ficha(), m)


def stock_baja(_):
    m1 = modal("Ajustar el stock", fila(field("Hay ahora", "18", suffix="u.", fid="a"), field("Contaste", "15", suffix="u.", fid="b")) + fila(field("Motivo", "Conté la góndola y faltan 3", fid="am"))
               + kv([("Diferencia", "−3 u.", RED)]) + nota("Queda registrado con tu usuario."), SP + btn("Volver", "sec") + btn("Guardar el ajuste", "pri", "check"), 380)
    m2 = modal("¿Dar de baja Coca-Cola 2,25 L?", f'<span style="font-size: 14px">No se va a poder vender ni aparece en la búsqueda. Las ventas viejas no cambian y lo podés reactivar desde «De baja».</span>'
               + aviso("at", "Está en el grupo «Coca-Cola 2,25 L».", "Al darlo de baja sale del grupo."), SP + btn("Volver", "sec") + btn("Dar de baja", "danger"), 420)
    return G("Ajustar stock y dar de baja", "Productos", "Productos", tp(0), lista() + ficha(), m1 + m2)


GR = [("Coca-Cola 2,25 L", "3 productos · Coca-Cola, Coca-Cola Zero y Sprite", "$3.950", "31,6 %"), ("Galletitas Bagley surtidas", "5 productos · Criollitas, Rex, Chocolinas y 2 más", "$2.350", "28 %"), ("Fideos Matarazzo 500 g", "6 productos · tallarín, mostachol, tirabuzón y 3 más", "$1.450", "33 %"),
      ("Yogur La Serenísima 190 g", "4 productos · frutilla, vainilla, durazno y natural", "$1.100", "24 %"), ("Jugo Tang", "8 productos · naranja, manzana, pera y 5 más", "$450", "40 %"), ("Alfajor Jorgito", "2 productos · negro y blanco", "$900", "35 %")]


def grupos_c(precio_distinto=False):
    l = "".join(f'<a href="#" style="display: flex; align-items: center; gap: 10px; height: 52px; padding: 0 12px; text-decoration: none; color: {INK}; {ROW}; {"background: " + SEL + "; box-shadow: inset 4px 0 0 " + NAVY if i == 0 else ""}"><span style="flex: 1; min-width: 0"><span style="display: block; font-weight: {700 if i == 0 else 600}; {NW}">{n}</span><span style="display: block; font-size: 11.5px; color: {INK2}; {NW}">{d}</span></span><span style="text-align: right"><b style="display: block">{p}</b><span style="font-size: 11.5px; color: {INK2}">ganás {g}</span></span></a>' for i, (n, d, p, g) in enumerate(GR))
    sug = "".join(f'<div style="display: flex; align-items: center; gap: 10px; min-height: 48px; padding: 4px 0; {ROW}"><span style="flex: 1; min-width: 0"><span style="display: block; font-weight: 600; {NW}">{n}</span><span style="display: block; font-size: 12px; color: {INK2}; {NW}">{d}</span></span>{btn("Crear el grupo", "sec", None, 28)}</div>' for n, d in SUG)
    izq = (f'<section aria-label="Grupos" style="flex: none; width: 440px; background: {SURF}; border: 1px solid {LINE}; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden"><div style="flex: none; padding: 10px; border-bottom: 1px solid {LINE}; display: flex">{buscar("Buscar un grupo")}</div>{l}'
           f'<div style="margin-top: auto; padding: 10px 12px; display: flex; flex-direction: column; gap: 4px; border-top: 1px solid {LINE}">{sec("Grupos sugeridos · 3")}<div style="font-size: 12px; color: {INK2}">Productos con el mismo nombre y precios parecidos.</div>{sug}</div></section>')
    integ = tabla([("Producto", None, "l"), ("Código", 130, "l"), ("Stock", 60, "r"), ("", 76, "r")], [[n, c, s, btn("Sacar", "sec", None, 28)] for n, c, s in (("Coca-Cola 2,25 L", "7790895000997", "18"), ("Coca-Cola Zero 2,25 L", "7790895067570", "9"), ("Sprite 2,25 L", "7790895001123", "11"))], h=40, label="Integrantes")
    der = panel(fila(field("Nombre del grupo", "Coca-Cola 2,25 L", flex="2", fid="gn"), field("Precio", "3.950", suffix="$", fid="gp"), field("Costo", "2.480", suffix="$", fid="gc"), sel("Impuestos", "+ IVA 21 %", flex="1.3"))
                + f'<div style="font-size: 13px"><b>Costo $3.000,80 · Ganás $949,20 (31,6 %)</b> <span style="color: {INK2}">· vale para los 3 productos.</span></div>'
                + aviso("at", "Cambió el costo: $2.650 en la compra del 18/12 (antes $2.480).", "Precio sugerido: $4.200. El precio no se cambia solo.", "Cambiar el precio del grupo")
                + sec("Productos del grupo · 3") + fila(buscar("Escaneá o buscá un producto para sumarlo", "", True), al="center") + integ
                + nota("Vacío: «Todavía no hay grupos. Sirven para cambiar de una vez el precio de productos que valen lo mismo.» El aviso de costo sale solo en los grupos con una compra más cara que su costo.") + SP
                + f'<div style="display: flex; align-items: center; gap: 10px; border-top: 1px solid {LINE}; padding-top: 8px"><span style="flex: 1; font-size: 12.5px; color: {INK2}">Solo se puede borrar un grupo sin productos.</span>{btn("Borrar el grupo", "danger", None, 32, APAG)}</div>',
                title="Coca-Cola 2,25 L", right=btn("Imprimir las 3 etiquetas", "sec", "printer", 32) + SUCIO + btn("Guardar", "pri", "check", 32))
    return izq + der


SUG = [("Yogur Ser 190 g", "Frutilla y Vainilla · de $1.200 a $1.250"), ("Gelatina Exquisita 40 g", "Frutilla, Cereza y Naranja · $650"), ("Turrón Arcor 25 g", "Maní y Maní con chocolate · de $380 a $400")]


def juntar(_):
    fl = [("Yogur Ser frutilla 190 g", "7791337002019", "$880", "$1.200", False), ("Yogur Ser vainilla 190 g", "7791337002026", "$910", "$1.250", True), ("Yogur Ser durazno 190 g", "7791337002033", "$895", "$1.250", False)]
    t = tabla([("Producto", None, "l"), ("Código", 130, "l"), ("Costo", 80, "r"), ("Precio", 80, "r"), ("Precio del grupo", 150, "l"), ("", 70, "r")],
              [[n, c, co, pr, radio("Queda este", on), btn("Sacar", "sec", None, 28)] for n, c, co, pr, on in fl], None, 42, "Productos elegidos")
    m = modal("Grupo nuevo", fila(field("Nombre del grupo", "Yogur Ser 190 g", fid="jn")) + sec("Productos · 3", '<span style="font-size: 12px; font-weight: 500">de 2 a 200</span>')
              + fila(buscar("Escaneá o buscá un producto para sumarlo", "", True)) + t
              + kv([("Precio del grupo", "$1.250"), ("Costo del grupo · el más alto", "$910"), ("Ganás", "$340 (27,2 %)")], True)
              + check("Mandar las etiquetas que cambian a la cola de impresión", True)
              + nota("Otros estados: si el precio elegido queda por debajo del costo más alto, aviso ámbar «Con $880 de precio perdés plata: el costo del grupo es $910.» y deja seguir. Errores: «Ese producto ya está en otro grupo.» · «Solo se pueden juntar productos normales.» · «Ese producto está dado de baja.» · «Ya hay un grupo con ese nombre.»"),
              SP + btn("Cancelar", "sec") + btn("Crear el grupo", "pri", "check"), 820, "Todos pasan a valer lo mismo. Elegí cuál de los precios queda.")
    return G("Juntar productos en un grupo", "Productos", "Productos", tp(1, btn("Grupo nuevo", "sec", "plus", 34)), grupos_c(), m)


def grupos(_): return G("Grupos de precio", "Productos", "Productos", tp(1, btn("Grupo nuevo", "sec", "plus", 34)), grupos_c())
def grupo_distinto(_):
    m = modal("El precio es distinto", f'<span style="font-size: 14px"><b>Fanta 2,25 L</b> hoy vale <b>$3.800</b> y el grupo <b>$3.950</b>. Al sumarlo toma el precio y el costo del grupo.</span>'
              + kv([("Precio de Fanta 2,25 L", "$3.800 → $3.950"), ("Costo", "$2.390 → $2.480")]) + check("Mandar su etiqueta a la cola de impresión", True), SP + btn("No sumarlo", "sec") + btn("Sumar con el precio del grupo", "pri", "check"), 500)
    return G("Sumar con precio distinto", "Productos", "Productos", tp(1, btn("Grupo nuevo", "sec", "plus", 34)), grupos_c(), m)


AUM = [("Coca-Cola 2,25 L", "grupo · 3 productos", "$3.950", "$4.250", "+7,6 %"), ("Fanta 1,5 L", "", "$2.900", "$3.100", "+6,9 %"), ("Sprite 500 ml", "", "$1.400", "$1.500", "+7,1 %"), ("Agua Villavicencio 2 L", "", "$1.650", "$1.800", "+9,1 %"),
       ("Cepita naranja 1 L", "el pack ×6 mantiene su precio", "$2.200", "$2.350", "+6,8 %"), ("Levité pomelo 1,5 L", "", "$1.900", "$2.050", "+7,9 %"), ("Schweppes tónica 1,5 L", "", "$2.750", "$2.950", "+7,3 %"), ("Paso de los Toros 1,5 L", "", "$2.800", "$3.000", "+7,1 %")]


def aumento_c(viejo=False):
    f = panel(sec("1 · Qué productos") + fila(sel("Rubro", "Almacén")) + fila(sel("Categoría", "Gaseosas y aguas")) + fila(sel("Marca", "Todas")) + fila(sel("Proveedor", "Distribuidora Sur"))
              + sec("2 · Cuánto") + seg(["Porcentaje", "Importe fijo"], 0, True) + fila(field("Aumento", "7", suffix="%", fid="au"), sel("Redondear hacia arriba a", "$50"))
              + check("Aumentar también el costo", False) + fila(btn("Ver cómo quedan", "sec", None, 36, "flex: 1; justify-content: center"))
              + nota("Para bajar precios, poné el número en negativo. El redondeo siempre es hacia arriba."), w=340, title="Aumentar precios")
    av = aviso("at", "Cambiaste los datos de la izquierda.", "Tocá «Ver cómo quedan» para actualizar la lista.", "Actualizar") if viejo else ""
    t = tabla([("Producto", None, "l"), ("", 280, "l"), ("Antes", 90, "r"), ("Después", 90, "r"), ("Cambio", 70, "r")], [[n, f'<span style="color: {INK2}; font-size: 12.5px">{d}</span>', a, f"<b>{b}</b>", c] for n, d, a, b, c in AUM], label="Vista previa")
    v = panel(av + t + nota("Un grupo de precio cuenta como una sola fila. 2 productos más abajo."), title="Cómo quedan · 12 productos", right=f'<span style="font-size: 12.5px; color: {INK2}">Todavía no se cambió nada</span>' + btn("Aplicar el aumento", "pri", "check", 32))
    return f + v


def aumento(_): return G("Aumentar precios", "Productos", "Productos", tp(2, ""), aumento_c())
def aumento_conf(_):
    m = modal("¿Aplicar el aumento?", f'<span style="font-size: 14px">Sube <b>7 %</b> el precio de <b>12 productos</b> de Gaseosas y aguas de Distribuidora Sur.</span>' + kv([("Productos que cambian", "12"), ("Packs con precio propio que no cambian", "1"), ("Etiquetas que van a la cola", "12")])
              + aviso("err", "2 precios cambiaron mientras mirabas la lista.", "Revisá de nuevo antes de aplicar.", "Ver de nuevo") + nota("El aviso rojo sale solo si alguien cambió un precio mientras tanto. Queda registrado quién aplicó el aumento."), SP + btn("Volver", "sec") + btn("Aplicar a los 12", "pri", "check"), 520)
    return G("Confirmar el aumento", "Productos", "Productos", tp(2, ""), aumento_c(True), m)


def categorias(_):
    mini = lambda on: f'<span role="switch" aria-checked="{"true" if on else "false"}" style="display: inline-flex; align-items: center; gap: 6px; font-size: 12.5px; font-weight: 600"><span style="box-sizing: border-box; width: 34px; height: 20px; border-radius: 10px; display: flex; align-items: center; padding: 0 3px; {"background: " + NAVY + "; justify-content: flex-end" if on else "background: #fff; border: 1.5px solid " + BORDE}"><span style="width: 14px; height: 14px; border-radius: 7px; background: {"#fff" if on else BORDE}"></span></span>{"Prendido" if on else "Apagado"}</span>'
    rub = lambda n, por: f'<span style="display: flex; align-items: center; gap: 8px">{chip(n, 18) if n in ("Almacén", "Verdulería", "Fiambrería", "Panadería") else f'<span style="flex: none; width: 18px; height: 18px; border-radius: 4px; background: {INK2}; color: #fff; font-size: 11px; font-weight: 800; display: flex; align-items: center; justify-content: center">{n[0]}</span>'}<span style="min-width: 0"><span style="display: block; font-weight: 600">{n}</span><span style="display: block; font-size: 11.5px; color: {INK2}; {NW}">{por}</span></span></span>'
    rb = tabla([("Rubro", None, "l"), ("Productos", 76, "r"), ("Botón en la caja", 124, "l"), ("", 70, "r")],
               [[rub(n, por), p, mini(on), btn("Borrar", "sec", None, 28, "" if ok else APAG)] for n, p, on, por, ok in (("Almacén", "894", 1, "24 categorías · con productos", 0), ("Verdulería", "118", 1, "6 categorías · con productos", 0), ("Fiambrería", "172", 1, "5 categorías · con productos", 0), ("Panadería", "64", 0, "4 categorías · con productos", 0), ("Kiosco", "0", 0, "Lo usa un CUIT", 0), ("Bazar", "0", 0, "Se puede borrar", 1))], 0, 48, "Rubros")
    cats = tabla([("Categoría", None, "l"), ("Margen sugerido", 130, "r"), ("Controla stock", 120, "l"), ("Productos", 90, "r"), ("", 70, "r")],
                 [[n, m, estado("Sí") if s else f'<span style="color: {INK2}">No</span>', p, btn("Editar", "sec", None, 28)] for n, m, s, p in (("Gaseosas y aguas", "30 %", 1, "86"), ("Yerbas e infusiones", "28 %", 1, "41"), ("Lácteos", "22 %", 1, "63"), ("Galletitas", "32 %", 1, "97"), ("Fideos y arroz", "33 %", 1, "58"), ("Limpieza", "38 %", 1, "112"), ("Golosinas", "45 %", 0, "140"), ("Dulces y mermeladas", "35 %", 1, "27"))], 0, 40, "Categorías")
    ed = fila(field("Nombre", "Gaseosas y aguas", flex="2", fid="cn"), sel("Rubro", "Almacén"), field("Margen sugerido", "30", suffix="%", fid="cm"), f'<div style="flex: 1; height: 34px; display: flex; align-items: center">{check("Controla stock", True)}</div>', btn("Guardar", "pri", "check", 34))
    return G("Categorías y rubros", "Productos", "Productos", tp(3, btn("Categoría nueva", "sec", "plus", 34)), panel(rb + fila(btn("Rubro nuevo", "sec", "plus", 32)) + f'<div style="font-size: 12.5px; color: {INK2}; line-height: 1.4">Con el botón apagado, las categorías del rubro no salen en el panel de la caja. Sus productos se siguen vendiendo y aparecen en Más usados.</div>' + nota("Borrar un rubro que no se puede: «Tiene productos.» · «Lo usa un CUIT para facturar.» · «Lo usa una cuenta de cobro.» El rubro define qué negocio puede facturar el producto."), w=580, title="Rubros · 6")
             + panel(cats + sec("Editar «Gaseosas y aguas»") + ed + nota("Nombre repetido: «Ya hay una categoría con ese nombre.» El cajero ve esta pantalla sin los botones."), title="Categorías de Almacén · 24"))


def genericos(_):
    rows = [[f"<b>0{i}</b>", n, c, m, btn("Editar", "sec", None, 28) + ""] for i, (n, c, m) in enumerate((("Fiambres", "Fiambrería", "35 %"), ("Pan", "Panadería", "50 %"), ("Facturas", "Panadería", "55 %"), ("Verdulería", "Verdulería", "45 %"), ("Huevos sueltos", "Almacén", "25 %"), ("Almacén varios", "Almacén", "30 %"), ("Bolsa de hielo", "Almacén", "40 %")), 1)]
    t = tabla([("Código", 70, "l"), ("Nombre en la caja", None, "l"), ("Categoría", 200, "l"), ("Margen estimado", 130, "r"), ("", 70, "r")], rows, 0, 40, "Genéricos")
    ed = panel(fila(field("Código", "01", fid="g0")) + fila(field("Nombre en la caja", "Fiambres", fid="g1")) + fila(sel("Categoría", "Fiambres · Fiambrería")) + fila(field("Margen estimado", "35", suffix="%", fid="g2"))
               + nota("El margen estimado sirve para calcular cuánto ganás con lo que se vende a importe libre.") + pin_row("Crear, cambiar o dar de baja un genérico pide el PIN del Dueño.") + fila(btn("Dar de baja", "danger"), SP, btn("Guardar", "pri", "check")), w=400, title="Genérico 01")
    return G("Genéricos", "Productos", "Productos", tp(4, btn("Genérico nuevo", "sec", "plus", 34)), panel(t + nota("Son los productos «a importe libre»: en la caja se elige el genérico y se escribe el importe. Quedan 2 códigos libres (08 y 09). Con los 9 usados: «Ya usaste los 9 códigos.»"), title="Genéricos · 7 de 9") + ed)


def sinonimos(_):
    sw = lambda on: f'<span role="switch" aria-checked="{"true" if on else "false"}" style="display: inline-flex; align-items: center; gap: 6px; font-size: 12.5px; font-weight: 600; color: {GREEN if on else "#5B6573"}"><span style="width: 30px; height: 16px; border-radius: 8px; background: {GREEN if on else "#A7AFBA"}; display: flex; align-items: center; justify-content: {"flex-end" if on else "flex-start"}; padding: 2px"><span style="width: 12px; height: 12px; border-radius: 50%; background: #fff"></span></span>{"Prendido" if on else "Apagado"}</span>'
    t = tabla([("Si escriben", 220, "l"), ("Busca también", None, "l"), ("Vale", 190, "l"), ("", 110, "l"), ("", 70, "r")], [[f"<b>{a}</b>", b, ("Solo en este sentido" if ("categoría" in b or a == "coca") else "En los dos sentidos"), sw(o), btn("Quitar", "sec", None, 28)] for a, b, o in (("birra", "cerveza", 1), ("gaseosa", "categoría Gaseosas y aguas", 1), ("coca", "Coca-Cola", 1), ("pañal", "pañales", 1), ("fiambre", "categoría Fiambres", 1), ("lavandina", "Ayudín", 0), ("yogurt", "yogur", 1))], None, 40, "Sinónimos")
    alta = fila(field("Si escriben", "", fid="s1"), sel("Busca también", "Una palabra", w=170), field("Palabra o categoría", "", flex="1.4", fid="s2"), btn("Agregar", "pri", "plus", 34))
    return G("Sinónimos", "Productos", "Productos", tp(5, ""), panel(aviso("info", "La búsqueda ya perdona errores de tipeo.", "Los sinónimos son para palabras distintas que quieren decir lo mismo.") + alta + t
             + nota("Con la búsqueda tolerante apagada: «La búsqueda tolerante está apagada: los sinónimos no se usan. Prendela en Configuración.»"), title="Sinónimos de búsqueda · 7"), col=False)


def balanza(_):
    b = panel(nota("Arma el archivo de productos pesables para cargar en la balanza con el programa del fabricante.") + kv([("Productos pesables", "64"), ("Con código de balanza (PLU)", "61"), ("Sin precio: no se exportan", "3", AMB), ("Última exportación", "15/12 · 09:30")])
              + aviso("ok", "Se exportaron 61 productos.", "Archivo: /var/lib/pos/balanza/plu-2026-12-22.txt") + fila(btn("Ver los 3 sin precio", "sec"), SP, btn("Exportar ahora", "pri"))
              + nota("Si no cambió nada: «La balanza ya estaba al día.» Lo puede hacer el cajero."), w=520, title="Exportar a la balanza")
    pasos = "".join(f'<span style="display: flex; align-items: center; gap: 6px; font-size: 13px; font-weight: {700 if i == 2 else 500}; color: {INK if i <= 2 else INK2}"><span style="width: 22px; height: 22px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 12px; font-weight: 800; {"background: " + NAVY + "; color: #fff" if i <= 2 else "border: 1.5px solid " + BORDE}">{i + 1}</span>{t}</span>' for i, t in enumerate(("Archivo", "Columnas", "Revisar", "Importar")))
    t = tabla([("Código", 130, "l"), ("Nombre", None, "l"), ("Precio", 80, "r"), ("Categoría sugerida", 190, "l"), ("", 150, "l")], [[c, n, p, k, e] for c, n, p, k, e in (("7790895000997", "COCA COLA 2.25", "$3.950", "Gaseosas y aguas", estado("Nuevo")), ("7790387113310", "YERBA PLAYADITO 1K", "$4.650", "Yerbas e infusiones", estado("Nuevo")),
              ("7790742333209", "LECHE LS 1L", "$1.850", "Lácteos", estado("Ya existe: se saltea", "off")), ("ABC-123", "BOLSA CAMISETA", "$50", "—", estado("Código con letras", "at")), ("7790040123456", "MERMELADA ARCOR 454", "$2.650", "Dulces y mermeladas", estado("Nuevo")))], None, 38, "Vista previa")
    imp = panel(f'<div style="display: flex; gap: 22px">{pasos}</div>' + kv([("Archivo", "productos-starpos.csv · 4.012 filas"), ("Productos nuevos", "3.874"), ("Ya existen: se saltean", "121"), ("Con problemas: no entran", "17", AMB)]) + t
                + fila(check("Sugerir la categoría con IA", True, "· manda solo los nombres a Gemini"), SP, btn("Volver", "sec"), btn("Importar 3.874 productos", "sec", "check")) + nota("Hoy esto se hace solo por línea de comandos. No pisa productos que ya existen."), title="Importar desde StarPOS", right=NUEVO)
    return G("Balanza e importar", "Productos", "Productos", tp(6, ""), b + imp)


# ---------- Ofertas
OF = [("Coca-Cola 2,25 L a $3.500", "Precio", "Vigente", "ok", "15/12 al 31/12", "14,1 %", "46 u."), ("2 × Yerba Playadito 1 kg", "Por cantidad", "Vence en 2 días", "at", "01/12 al 24/12", "18 %", "31 u."), ("Fernet + Coca", "Combo", "Vigente", "ok", "20/12 al 05/01", "21 %", "12 u."),
      ("Llevando queso, salame más barato", "Venta cruzada", "Bajo tu margen", "err", "18/12 al 28/12", "7 %", "9 u."), ("Pan dulce a $6.900", "Precio", "Borrador", "info", "sin fechas", "25 %", "—"), ("3 × 2 en Jugo Tang", "Por cantidad", "Terminada", "off", "01/11 al 30/11", "22 %", "204 u.")]


def ofertas(_):
    card = lambda n, t, d, k: f'<div style="flex: 1; border: 1px solid {LINE}; border-radius: 8px; background: #fff; padding: 10px 14px"><div style="font-size: 12.5px; font-weight: 700; color: {INK2}">{t}</div><div style="display: flex; align-items: baseline; gap: 8px"><span style="font-size: 28px; font-weight: 900; letter-spacing: -0.02em">{n}</span>{estado(d, k) if d else ""}</div></div>'
    cards = f'<div style="flex: none; display: flex; gap: 12px">{card("3", "Vigentes", "", "ok")}{card("1", "Vencen pronto", "en 2 días", "at")}{card("1", "Bajo tu margen", "revisala", "err")}{card("$38.400", "Ganaste con ofertas este mes", "", "ok")}</div>'
    t = tabla([("Oferta", None, "l"), ("Tipo", 130, "l"), ("Estado", 150, "l"), ("Fechas", 130, "l"), ("Ganás", 70, "r"), ("Vendido", 70, "r"), ("", 180, "r")],
              [[n, tp_, estado(e, k), f, g, v, (f'<span style="display: inline-flex; gap: 6px">{btn("Cartel", "sec", None, 28)}{btn("WhatsApp", "sec", None, 28)}</span>' if n == OF[0][0] else "")] for n, tp_, e, k, f, g, v in OF], 0, 42, "Ofertas")
    p = panel(fila(buscar("Buscar una oferta"), filtros(["Todas", "Vigentes", "Borradores", "Terminadas"], 0), al="center", gap=12) + t + nota("«Cartel» y «WhatsApp» aparecen en la oferta elegida, si está vigente. Enter o doble clic la abre. Vacío: «Todavía no armaste ninguna oferta.» Error: «No se pudieron cargar las ofertas. Probá de nuevo.»"), pad=12)
    return G("Lista de ofertas", "Ofertas", "Ofertas", tabs(TO, 0, btn("Imprimir carteles de las vigentes", "sec", "printer", 34) + btn("Oferta nueva", "pri", "plus", 34)), cards + p, col=True)


def bigw(v, lab):
    return f'<div style="border: 1px solid {LINE}; border-radius: 6px; padding: 8px 12px"><div style="font-size: 12px; font-weight: 700; color: {INK2}">{lab}</div><div style="font-size: 30px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.1">{v}</div></div>'


def oferta_c(piso=False, vendida=False):
    dis = ""
    ro = f"background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 8px 10px" if vendida else ""
    cand = (f'<div style="display: flex; align-items: center; gap: 6px; font-size: 12.5px; font-weight: 700; color: {INK2}">{icon("lock", 14)}Solo lectura: ya tuvo ventas</div>' if vendida else "")
    izq = panel((aviso("info", "Esta oferta ya tuvo ventas.", "Solo se puede cambiar el título y la fecha de fin.") if vendida else "")
                + fila(field("Título", "Coca-Cola 2,25 L a $3.500", fid="ot")) + f'<div style="{ro}; display: flex; flex-direction: column; gap: 10px">{cand}<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">Tipo de oferta</div>{seg(["Precio", "Por cantidad", "Combo", "Venta cruzada"], 0, True)}</div>'
                + sec("Productos") + fila(buscar("Escaneá o buscá un producto para sumarlo"), al="center")
                + tabla([("Producto", None, "l"), ("Precio normal", 110, "r"), ("Costo", 90, "r"), ("", 70, "r")], [["Coca-Cola 2,25 L · grupo de 3", "$3.950", "$3.000,80", btn("Sacar", "sec", None, 28)]], None, 40, "Productos de la oferta")
                + sec("Precio de la oferta") + fila(field("Precio en oferta", "3.200" if piso else "3.500", suffix="$", fid="op"), f'<span title="Cambiar uno cambia el otro" style="height: 34px; display: flex; align-items: center; color: {INK2}">{icon("transfer", 16)}</span>', field("Margen que queda", "6,2" if piso else "14,3", suffix="%", fid="om"), field("Margen mínimo", "10", suffix="%", fid="oi")) + nota("El precio y el margen se calculan entre sí. Se usa el costo real, de la compra del 15/12; sin compras cargadas diría costo estimado.") + '</div>'
                + (aviso("err", "Queda por debajo de tu margen mínimo (10 %).", "Se puede activar igual con el PIN del Dueño.") + pin_row("Activar una oferta bajo el margen mínimo queda registrado.") if piso else "")
                + sec("Cuándo") + fila(f'<div style="flex: 1; display: flex; {dis}">{field("Desde", "15/12/2026", fid="od")}</div>', field("Hasta", "31/12/2026", fid="oh"), sel("Días", "Todos los días"))
                + (aviso("at", "Se pisa con «Fernet + Coca» del 20/12 al 05/01.", "En la caja se aplica la que más le conviene al cliente.") if not piso and not vendida else "")
                + SP + f'<div style="display: flex; align-items: center; gap: 10px; border-top: 1px solid {LINE}; padding-top: 8px"><span style="flex: 1; font-size: 12.5px; color: {INK2}">Terminarla la saca de la caja hoy. No se borra.</span>{btn("Terminar la oferta", "danger", None, 32)}</div>',
                flex="1.25", title="Coca-Cola 2,25 L a $3.500", right=estado("Vigente") + ("" if vendida else SUCIO) + btn("Guardar", "pri", "check", 32, APAG if vendida else ""))
    der = (panel(bigw("$199,20 por unidad" if piso else "$499,20 por unidad", "Ganás con la oferta") + kv([("Ganás sin la oferta", "$949,20 por unidad"), ("Para ganar lo mismo tenés que vender", "4,8 veces más" if piso else "1,9 veces más"), ("Venías vendiendo", "4,7 u. por día")])
                 + (aviso("err", "No conviene.", "Tendrías que vender 23 por día.") if piso else aviso("at", "Hoy no conviene: vendés 6,6 por día y necesitás 9.", "")), title="¿Conviene?", flex="none")
           + panel(kv([("Vendidas en 7 días", "46 u. · 6,6 por día"), ("Antes de la oferta", "4,7 por día"), ("Ganaste con la oferta", "$22.963"), ("Habrías ganado sin ella", "$31.229", AMB)]) + nota("La caja la ofreció 41 veces y la aceptaron 17. Todavía no llega a compensar: faltan 2,3 ventas por día.")
                   + fila(btn("Hacer el cartel", "sec", "printer"), btn("Publicar en WhatsApp", "sec")), title="Cómo le fue"))
    return izq + f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{der}</div>'


def oferta(_): return G("Ficha y simulador", "Ofertas", "Ofertas", tabs(TO, 0, btn("Volver a la lista", "sec", None, 34)), oferta_c())
def oferta_piso(_): return G("Bajo el margen mínimo", "Ofertas", "Ofertas", tabs(TO, 0, btn("Volver a la lista", "sec", None, 34)), oferta_c(piso=True))
def oferta_vendida(_): return G("Oferta con ventas", "Ofertas", "Ofertas", tabs(TO, 0, btn("Volver a la lista", "sec", None, 34)), oferta_c(vendida=True))


def ideas(_):
    rows = [[f'<b>{a}</b> + <b>{b}</b><div style="font-size: 12px; color: #4A5766">«{a.split()[0]} + {b.split()[0]}: llevá los dos y ahorrá»</div>', c, d, btn("Armar la oferta", "sec", None, 28)] for a, b, c, d in (("Fernet Branca 750 ml", "Coca-Cola 2,25 L", "35 de 120 ventas", "Aguanta hasta $1.200 de descuento"), ("Yerba Playadito 1 kg", "Azúcar Ledesma 1 kg", "28 de 96 ventas", "Aguanta hasta $650"), ("Queso cremoso", "Salame Milán", "22 de 81 ventas", "Aguanta hasta $900"), ("Pan francés", "Jamón cocido", "41 de 201 ventas", "Aguanta hasta $400"), ("Fideos Matarazzo", "Salsa Arcor", "19 de 88 ventas", "Aguanta hasta $300"))]
    t = tabla([("Se llevan juntos", None, "l"), ("Cuántas veces", 170, "l"), ("Cuánto podés rebajar", 280, "l"), ("", 140, "r")], rows, 0, 50, "Ideas")
    return G("Ideas", "Ofertas", "Ofertas", tabs(TO, 1, sel("", "Últimos 90 días", w=170)), panel(aviso("info", "Productos que tus clientes ya compran juntos.", "«Armar la oferta» deja un borrador de combo, con el título y el texto ya redactados: no activa nada.") + t
             + nota("«35 de 120»: de 120 ventas con Fernet, 35 llevaron también Coca-Cola. Sin ventas suficientes: «Todavía no hay ventas suficientes para sugerir ideas. Volvé en unos días.»"), title="Ideas: se llevan juntos"))


def whatsapp(_):
    ofs = [("Coca-Cola 2,25 L", "$3.950", "$3.500"), ("Yerba Playadito 1 kg", "2 × $9.300", "2 × $8.400"), ("Jamón cocido Paladini", "$14.900/kg", "$12.900/kg")]
    ren = "".join(f'<div style="display: flex; align-items: baseline; gap: 8px; width: 100%; padding: 5px 0; border-top: 1px solid #2B4A78"><span style="flex: 1; min-width: 0; text-align: left"><b style="display: block; font-size: 13.5px; {NW}">{n}</b><span style="font-size: 12px; text-decoration: line-through; color: #D7E0EE">{a_}</span></span><b style="font-size: {26 if i == 0 else 19}px; font-weight: 900; letter-spacing: -0.02em; color: {YEL if i == 0 else "#fff"}; white-space: nowrap">{p}</b></div>' for i, (n, a_, p) in enumerate(ofs))
    prev = (f'<div style="width: 290px; height: 290px; flex: none; box-sizing: border-box; background: {NAVY}; border-radius: 8px; color: #fff; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 6px; text-align: center; padding: 16px 18px"><span style="background: #fff; color: {NAVY2}; font-weight: 900; font-size: 13.5px; padding: 3px 12px; border-radius: 4px">OFERTAS DE LA SEMANA</span>'
            f'{ren}<span style="font-size: 12px; color: #D7E0EE">Hasta el 31/12 · El Molino</span></div>')
    eleg = "".join(f'<div style="display: flex; align-items: center; min-height: 34px; {ROW}">{check(n, on, s_)}</div>' for n, on, s_ in (("Coca-Cola 2,25 L a $3.500", True, ""), ("2 × Yerba Playadito 1 kg", True, ""), ("Jamón cocido a $12.900/kg", True, ""), ("Fideos Matarazzo 3 × 2", False, ""), ("Galletitas Bagley surtidas", False, ""), ("Aceite Natura 900 ml", False, "")))
    txt = "🛒 ¡Ofertas de la semana en El Molino!<br>• Coca-Cola 2,25 L a <b>$3.500</b><br>• 2 yerbas Playadito 1 kg por <b>$8.400</b><br>• Jamón cocido Paladini a <b>$12.900 el kilo</b><br>Hasta el 31/12 o hasta agotar stock.<br>📍 Av. San Martín 1420"
    lab = lambda t, r="": f'<div style="display: flex; align-items: center; gap: 8px; font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px"><span style="flex: 1">{t}</span>{r}</div>'
    m = modal("Publicar en WhatsApp", f'<div style="display: flex; gap: 16px"><div style="flex: none; width: 230px">{lab("Ofertas de la pieza · 3 de 6")}{eleg}<div style="font-size: 12px; color: {INK2}; margin-top: 6px">Solo las vigentes. Hasta 6 por pieza.</div></div>{prev}'
              f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 10px"><div>{lab("Formato")}{seg(["Posteo (cuadrado)", "Estado (vertical)"], 0, True)}</div>'
              f'<div>{lab("Texto", f"<span style=&quot;font-weight: 500&quot;>IA: 3 de 30 hoy</span>")}<div style="border: 1px solid {BORDE}; border-radius: 6px; padding: 8px 10px; font-size: 13.5px; line-height: 1.5">{txt}</div></div>'
              + fila(btn("Proponer el texto con IA", "sec", None, 32), f'<span style="flex: 1; font-size: 12px; color: {INK2}; line-height: 1.35">Pide el PIN del Dueño. Cada pedido cuenta en el cupo del día.</span>', al="center")
              + aviso("off", "Sin internet no se abre WhatsApp Web.", "Copiar la imagen y el texto anda igual.") + '</div></div>'
              + nota("Texto con IA, otros estados: «Pensando el texto…» · «Hoy ya usaste las 30 consultas de la IA.» · «La IA está apagada. Prendela en Configuración.» · «Falta cargar la clave de la IA.» · «Sin internet no se puede pedir el texto.» · «La IA tardó demasiado. Probá de nuevo.» El texto propuesto reemplaza al escrito y se puede corregir a mano. Con una oferta que ya venció: «Esa oferta ya no está vigente.»"),
              f'<span style="font-size: 12.5px; color: {INK2}">El sistema no manda nada solo: vos lo pegás en WhatsApp.</span>' + SP + btn("Copiar la imagen", "sec") + btn("Copiar el texto", "sec") + btn("Abrir WhatsApp Web", "pri"), 980)
    return G("Publicar en WhatsApp", "Ofertas", "Ofertas", tabs(TO, 0, btn("Volver a la lista", "sec", None, 34)), oferta_c(), m)


# ---------- Etiquetas y carteles
def etiqueta_prev(nombre="Coca-Cola 2,25 L", precio="$3.950", unit="$1.755,56 por litro", w=250, cod="7790895000997"):
    bars = "".join(f'<span style="width: {2 if i % 3 else 3}px; height: 26px; background: #000; margin-right: {1 if i % 2 else 2}px"></span>' for i in range(30))
    return (f'<div aria-label="Vista previa de la etiqueta" style="flex: none; width: {w}px; background: #fff; border: 1px solid #000; padding: 10px 12px; display: flex; flex-direction: column; gap: 2px; color: #000">'
            f'<b style="font-size: 15px; line-height: 1.15">{nombre}</b><b style="font-size: 40px; font-weight: 900; letter-spacing: -0.03em; line-height: 1.05">{precio}</b><span style="font-size: 11.5px">{unit}</span><div style="display: flex; margin-top: 4px">{bars}</div><span style="font-size: 10px">{cod} · 22/12/2026</span></div>')


COLA = [("Coca-Cola 2,25 L", "Cambió el precio", "$3.700 → $3.950", 1), ("Coca-Cola Zero 2,25 L", "Cambió el precio", "$3.700 → $3.950", 1), ("Sprite 2,25 L", "Cambió el precio", "$3.700 → $3.950", 1), ("Mermelada Arcor durazno 454 g", "Producto nuevo", "$2.650", 1),
        ("Jamón cocido Paladini", "Cambió el precio", "$13.900 → $14.900 el kilo", 1), ("Leche La Serenísima 1 L", "La pediste vos", "$1.850", 1), ("Bolsa camiseta", "Producto nuevo", "Sin precio: no se imprime", 0)]


def etiquetas_c(falla=False):
    t = tabla([("", 22, "l"), ("Producto", None, "l"), ("Por qué", 150, "l"), ("Precio", 210, "l"), ("", 70, "r")], [[cb(bool(o)), n, m, p if o else estado(p, "at"), btn("Quitar", "sec", None, 28)] for n, m, p, o in COLA], 0, 40, "Cola de etiquetas")
    av = aviso("err", "La impresora no respondió. Se imprimieron 2 de 6.", "Las 4 que faltan siguen en la cola.", "Imprimir las 4 que faltan") if falla else ""
    izq = panel(av + fila(buscar("Escaneá o buscá un producto para sumar su etiqueta", "", True), sel("", "Sumar por categoría…", w=200), al="center") + t
                + nota("Las etiquetas entran solas a la cola cuando cambia un precio o se crea un producto. Vacío: «No hay etiquetas para imprimir.»"), flex="1.5", title="Para imprimir · 6", right=btn("Vaciar la cola", "sec", None, 32))
    der = panel(fila(sel("Modelo", "Góndola 80 mm · precio grande")) + f'<div style="flex: none; background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 18px; display: flex; justify-content: center">{etiqueta_prev()}</div>'
                + nota("Así sale la que está elegida en la lista. Los pesables muestran el precio por kilo y cada 100 g.") + kv([("Etiquetas marcadas", "6"), ("Impresora", "Epson · lista")]) + SP
                + fila(btn("Imprimir 6 etiquetas", "pri", "printer", 40, "flex: 1; justify-content: center")) + nota("Si un modelo propio no se puede armar: «Ese modelo no se pudo armar. Se usó el de fábrica.»"), w=420, title="Cómo salen")
    return izq + der


def etiquetas(_): return G("Etiquetas de góndola", "Etiquetas", "Etiquetas", tabs(TE, 0), etiquetas_c(), quien="Ana · Cajero")
def etiquetas_falla(_): return G("La impresora no respondió", "Etiquetas", "Etiquetas", tabs(TE, 0), etiquetas_c(True), quien="Ana · Cajero")


def cartel_prev():
    return (f'<div aria-label="Vista previa del cartel" style="width: 300px; height: 212px; background: #fff; border: 1px solid #000; color: #000; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 2px; text-align: center">'
            f'<b style="font-size: 20px; letter-spacing: .08em">OFERTA</b><b style="font-size: 19px">Coca-Cola 2,25 L</b><b style="font-size: 62px; font-weight: 900; letter-spacing: -0.03em; line-height: 1">$3.500</b><span style="font-size: 12px">Antes $3.950 · hasta el 31/12</span></div>')


def carteles(_):
    rows = [[cb(o), n, e, f'<span style="display: inline-flex; align-items: center; gap: 4px">{ibtn("Menos copias", "minus")}<b style="width: 18px; text-align: center">{c}</b>{ibtn("Más copias", "plus")}</span>'] for n, e, c, o in (("Coca-Cola 2,25 L a $3.500", estado("Pendiente: cambió la oferta", "at"), 2, True), ("Fernet + Coca", estado("Pendiente: oferta nueva", "at"), 1, True), ("2 × Yerba Playadito 1 kg", estado("Ya impreso el 01/12"), 1, False), ("Llevando queso, salame más barato", estado("Ya impreso el 18/12"), 1, False))]
    izq = panel(tabla([("", 22, "l"), ("Oferta vigente", None, "l"), ("Cartel", 230, "l"), ("Copias", 90, "l")], rows, 0, 42, "Carteles") + aviso("at", "1 cartel quedó en cola.", "La impresora no respondió: sale cuando vuelva.", "Reintentar")
                + nota("Hasta 20 carteles por tanda. Con la cola llena: «Ya hay 20 carteles esperando. Imprimí esos primero.»"), flex="1.4", title="Carteles de oferta", right=btn("Lista de todas las ofertas", "sec", "printer", 32))
    der = panel(f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">Dónde va</div>{seg(["Góndola", "Mostrador", "Estante", "Vidriera A4"], 1, True)}</div>' + fila(sel("Modelo", "Clásico blanco y negro"), sel("En la hoja A4", "De a 2 por hoja"))
                + f'<div style="flex: none; background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 16px; display: flex; justify-content: center">{cartel_prev()}</div>' + nota("«Vidriera A4» sale como PDF (hoja entera, de a 2 o de a 4); los demás, por la Epson. El cartel lleva el precio por litro o por kilo: «$1.556 el litro».")
                + SP + fila(btn("Guardar como PDF", "sec", None, 40), btn("Imprimir 3 carteles", "pri", "printer", 40, "flex: 1; justify-content: center")), w=440, title="Cómo sale")
    return G("Carteles de oferta", "Etiquetas", "Etiquetas", tabs(TE, 1), izq + der)


def modelos_c():
    def card(n, tipo, origen, usa=False, cartel=False):
        mini = f'<div style="height: 84px; background: {BG}; border-bottom: 1px solid {LINE}; display: flex; align-items: center; justify-content: center"><div style="width: {110 if cartel else 96}px; height: {62 if cartel else 50}px; background: #fff; border: 1px solid #000; display: flex; flex-direction: column; align-items: center; justify-content: center; color: #000; font-size: 8px; font-weight: 700">{"OFERTA" if cartel else "Producto"}<b style="font-size: 18px; font-weight: 900">$3.950</b></div></div>'
        return (f'<div style="border: {"2px solid " + NAVY if usa else "1px solid " + LINE}; border-radius: 8px; overflow: hidden; background: #fff; display: flex; flex-direction: column">{mini}<div style="padding: 8px 10px; display: flex; flex-direction: column; gap: 4px"><b style="{NW}">{n}</b>'
                f'<span style="font-size: 12px; color: {INK2}">{tipo} · {origen}</span>{estado("Se usa siempre") if usa else ""}<div style="display: flex; gap: 6px; flex-wrap: wrap">{btn("Probar", "sec", None, 28)}{"" if usa else btn("Usar siempre", "sec", None, 28)}{btn("Eliminar", "danger", None, 28) if origen == "tuyo" else ""}</div></div></div>')
    g = lambda xs: f'<div style="display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px">{"".join(xs)}</div>'
    return (panel(sec("Etiquetas de góndola") + g([card("Góndola 80 mm · precio grande", "Etiqueta", "de fábrica", True), card("Góndola 80 mm · con foto", "Etiqueta", "de fábrica"), card("Etiqueta El Molino", "Etiqueta", "tuyo"), card("Etiqueta chica doble", "Etiqueta", "tuyo")])
                  + sec("Carteles de oferta") + g([card("Clásico blanco y negro", "Cartel", "de fábrica", True, True), card("Precio gigante", "Cartel", "de fábrica", False, True), card("Cartel fiambrería", "Cartel", "tuyo", False, True)])
                  + nota("Hasta 20 modelos tuyos (tenés 3). Los de fábrica no se eliminan; «Restaurar» vuelve a usar el de fábrica."), title="Mis modelos", right=btn("Restaurar los de fábrica", "sec", None, 32) + btn("Subir un modelo", "pri", "plus", 32)))


def modelos(_): return G("Mis modelos", "Etiquetas", "Etiquetas", tabs(TE, 2), modelos_c())
def modelo_subir(_):
    m = modal("Subir un modelo", f'<div style="display: flex; gap: 16px"><div style="flex: 1; display: flex; flex-direction: column; gap: 10px">{seg(["Etiqueta", "Cartel"], 0, True)}{fila(field("Nombre", "Etiqueta navidad", fid="mn"))}'
              f'<div style="border: 1px dashed {BORDE}; border-radius: 6px; padding: 14px; text-align: center; font-size: 13px; color: {INK2}"><b style="color: {INK}">etiqueta-navidad.svg</b> · 14 KB<br>Arrastrá otro archivo o {btn("Elegir archivo", "sec", None, 28, "display: inline-flex; vertical-align: middle")}</div>'
              + aviso("ok", "El archivo pasó la revisión.", "Se puede guardar.") + nota("El archivo es un dibujo SVG con marcas como {nombre} y {precio}. Si no pasa la revisión, dice por qué y no deja guardar: «Este archivo no se puede usar: tiene una imagen de internet. El modelo tiene que traer todo adentro.»") + '</div>'
              f'<div style="flex: none; width: 290px; display: flex; flex-direction: column; gap: 8px"><div style="font-size: 12px; font-weight: 600; color: {INK2}">Así sale con un producto de verdad</div><div style="background: {BG}; border: 1px solid {LINE}; border-radius: 6px; padding: 16px; display: flex; justify-content: center">{etiqueta_prev(w=230)}</div>{fila(btn("Imprimir una de prueba", "sec", "printer", 32))}</div></div>',
              SP + btn("Volver", "sec") + btn("Guardar el modelo", "pri", "check"), 740)
    return G("Subir un modelo", "Etiquetas", "Etiquetas", tabs(TE, 2), modelos_c(), m)


GRUPOS = [
    ("Productos", [("Productos", productos), ("Producto-nuevo", producto_nuevo), ("Codigo-sin-cargar", sin_codigo), ("Vista-del-cajero", cajero), ("Salir-sin-guardar", salir_sin_guardar), ("Guardado-parcial", guardado), ("Foto", foto), ("Stock-y-baja", stock_baja)]),
    ("Grupos de precio y aumentos", [("Grupos", grupos), ("Grupo-nuevo", juntar), ("Grupo-precio-distinto", grupo_distinto), ("Cambiar-precio-del-grupo", cambiar_grupo), ("Aumento", aumento), ("Aumento-confirmar", aumento_conf)]),
    ("Catálogo", [("Categorias", categorias), ("Genericos", genericos), ("Sinonimos", sinonimos), ("Balanza-e-importar", balanza)]),
    ("Ofertas", [("Ofertas", ofertas), ("Oferta", oferta), ("Oferta-bajo-margen", oferta_piso), ("Oferta-con-ventas", oferta_vendida), ("Ideas", ideas), ("WhatsApp", whatsapp)]),
    ("Etiquetas y carteles", [("Etiquetas", etiquetas), ("Etiquetas-falla", etiquetas_falla), ("Carteles", carteles), ("Modelos", modelos), ("Modelo-subir", modelo_subir)]),
]
