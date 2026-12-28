"""Tanda 4 · Pantallas que faltaban para cubrir todos los requisitos."""
from gestion import *
from config import sw


def fondo_venta():
    its = tabla([("Cant.", 70, "r"), ("Producto", None, "l"), ("Importe", 110, "r")], [["2", "Coca-Cola 2,25 L", "$7.900"], ["0,285 kg", "Jamón cocido Paladini", "$4.246,50"], ["1", "Pan lactal Fargo blanco", "$3.200"], ["3", "Leche La Serenísima 1 L", "$5.550"]], None, 36, "Productos")
    pagos = tabla([("Pago", None, "l"), ("Importe", 110, "r"), ("Comprobante", 240, "l")], [["Transferencia · MP Local", "$12.000", estado("Factura C 0003-00001912", "ok")], ["Tarjeta · Point · MP Local", "$5.896,50", estado("Factura C 0003-00001913", "ok")], ["Efectivo", "$3.000", "Sin factura"]], None, 36, "Pagos")
    return panel(its + pagos + SP, title="Venta 1.284 · hoy 19:52 · $20.896,50", right=btn("Devolver", "danger", None, 32) + btn("Nota de crédito", "danger", None, 32))


def nc_venta(_):
    comp = (radio("Factura C 0003-00001912 · $12.000", True, "transferencia · ya se le devolvieron $2.000") + radio("Factura C 0003-00001913 · $5.896,50", False, "tarjeta"))
    m = modal("Hacer una nota de crédito", f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}">¿De qué factura?</div>{comp}</div>'
              + fila(f'<div style="flex: 1"><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">Cuánto</div>{seg(["Todo lo que queda", "Una parte"], 1)}</div>', field("Importe", "4.246,50", suffix="$", w=170, fid="nci"))
              + kv([("Factura", "$12.000"), ("Ya devuelto con nota de crédito", "−$2.000"), ("Como mucho se puede hacer por", "$10.000")], True)
              + fila(field("Motivo", "Devolvió el jamón", fid="ncm")) + pin_row("La nota de crédito pide el PIN del Dueño.")
              + nota("Con un importe mayor: «No puede superar lo que queda de la factura: $10.000.» Sale con el mismo CUIT y el mismo cliente que la factura. No se puede hacer con la factura en trámite o rechazada, ni con otra nota de crédito pendiente. No devuelve la plata: eso es la devolución."),
              SP + btn("Volver", "sec") + btn("Hacer la nota de crédito por $4.246,50", "danger"), 600, "Venta 1.284")
    return G("Nota de crédito de una venta", "Caja", "Caja", "", fondo_venta(), m, quien="Ana · Cajero")


def dev_fiado(_):
    m1 = modal("Devolver · venta 1.203 fiada", tabla([("", 24, "l"), ("Producto", None, "l"), ("Devuelve", 90, "r"), ("Importe", 90, "r")], [[cb(True), "Yerba Playadito 1 kg", "1 de 1", "$4.650"], [cb(False), "Azúcar Ledesma 1 kg", "0 de 2", "—"]], None, 36, "Qué devuelve")
               + aviso("info", "La venta fue fiada a Marta Giménez.", "No sale plata de la caja: se le descuenta de lo que debe.") + kv([("Debe ahora", "$18.400"), ("Se le descuenta", "−$4.650"), ("Va a deber", "$13.750")], True)
               + fila(field("Motivo", "Estaba vencida", fid="dfm")) + pin_row("La devolución pide el PIN del Dueño.") + nota("El descuento se aplica primero a esta misma compra. Si ya la había pagado, le queda saldo a favor."),
               SP + btn("Volver", "sec") + btn("Devolver $4.650", "danger"), 540)
    m2 = modal("¿Anular la venta 1.284?", f'<span style="font-size: 14px">Se devuelve <b>toda</b> la venta: <b>$20.896,50</b>.</span>' + kv([("Efectivo · sale del cajón", "$3.000"), ("Transferencia · se devuelve en Mercado Pago", "$12.000"), ("Tarjeta · se devuelve en la terminal", "$5.896,50")])
               + aviso("at", "Tiene 2 facturas.", "Se hace una nota de crédito por cada una.") + fila(field("Motivo", "", fid="avm")) + err("Escribí el motivo.") + pin_row("Anular una venta pide el PIN del Dueño."),
               SP + btn("Volver", "sec") + btn("Anular la venta", "danger"), 520)
    return G("Devolver un fiado y anular", "Caja", "Caja", "", fondo_venta(), m1 + m2, quien="Ana · Cajero")


def pasos_imp(i):
    out = ""
    ps = ["Archivo", "Columnas", "Revisar", "Resumen"]
    for k, t in enumerate(ps):
        if k < i: c, mk = f"background: {GREEN}; color: #fff; border: 2px solid {GREEN}", icon("check", 13, sw=3)
        elif k == i: c, mk = f"background: {NAVY}; color: #fff; border: 2px solid {NAVY}", str(k + 1)
        else: c, mk = f"background: #fff; color: {INK2}; border: 2px solid {BORDE}", str(k + 1)
        out += f'<span style="display: flex; align-items: center; gap: 7px; font-size: 13.5px; font-weight: {700 if k == i else 500}"><span style="width: 24px; height: 24px; border-radius: 12px; display: flex; align-items: center; justify-content: center; font-size: 12.5px; font-weight: 800; {c}">{mk}</span>{t}</span>'
        if k < 3: out += f'<span style="width: 40px; height: 2px; background: {GREEN if k < i else LINE}"></span>'
    return f'<div style="display: flex; align-items: center; gap: 10px; margin-left: 12px">{out}</div>{SP}'


def IMP(t, i, content, right=""):
    return G(t, "Productos", "Productos", f'<span style="margin-left: 8px; font-size: 14px; font-weight: 600; color: {INK2}">Traer productos de StarPOS</span>' + pasos_imp(i) + right, content)


def imp_archivo(_):
    izq = panel(f'<div style="flex: none; height: 150px; border: 2px dashed {BORDE}; border-radius: 8px; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 6px"><b>productos-starpos.csv</b><span style="font-size: 12.5px; color: {INK2}">4.012 renglones · 612 KB</span>{btn("Elegir otro archivo", "sec", None, 30)}</div>'
                + aviso("ok", "Lo pudimos leer.", "Se reconoció solo cómo está armado el archivo.") + fila(sel("Los datos se separan con", "Punto y coma ( ; )"), sel("Las letras con tilde están en", "Formato de Windows"))
                + nota("StarPOS exporta en formato de Windows. Si los nombres se ven con signos raros, cambiá la segunda opción. Archivo ilegible: «No pudimos leer ese archivo. Exportalo de nuevo desde StarPOS como CSV.»") + SP + fila(SP, btn("Seguir", "pri", None, 40), al="center"), w=520, title="1 · El archivo")
    prev = panel(tabla([("codigo", 130, "l"), ("descripcion", None, "l"), ("precio", 90, "r"), ("costo", 90, "r"), ("rubro", 120, "l")], [["7790895000997", "COCA COLA 2.25L", "3950,00", "2480,00", "BEBIDAS"], ["7790040123456", "MERMELADA ARCOR DZNO 454", "2650,00", "1600,00", "ALMACEN"], ["Ver1356", "VERDULERIA", "0,00", "0,00", "VERDULERIA"], ["110", "JAMON COCIDO PALADINI", "14900,00", "9800,00", "FIAMBRES"], ["7791234500012", "GALLETITAS SONRISAS 118G", "1350,00", "820,00", "ALMACEN"], ["05", "PAN FRANCES", "2800,00", "1400,00", "PANADERIA"], ["7798085680019", "YERBA PLAYADITO 1KG", "4650,00", "3410,00", "ALMACEN"], ["A12", "BOLSA DE HIELO", "2500,00", "1100,00", "VARIOS"]], None, 36, "Vista previa")
                 + nota("Así se ven los primeros renglones del archivo. No se guardó nada todavía."), title="Así se lee")
    return IMP("Importar · archivo", 0, izq + prev)


def imp_columnas(_):
    filas = [("Código de barras", "codigo", "7790895000997", "ok"), ("Nombre", "descripcion", "COCA COLA 2.25L", "ok"), ("Precio de venta", "precio", "3950,00", "ok"), ("Costo", "costo", "2480,00", "ok"), ("Categoría", "rubro", "BEBIDAS", "ok"), ("Stock", "No traer", "—", "off"), ("Proveedor", "No traer", "—", "off"), ("Marca", "No está en el archivo", "—", "at")]
    t = tabla([("Dato del producto", 200, "l"), ("Columna del archivo", 260, "l"), ("Ejemplo", None, "l"), ("", 170, "l")], [[f"<b>{a}</b>", f'<span style="display: inline-flex; align-items: center; gap: 6px; border: 1px solid {BORDE}; border-radius: 6px; height: 30px; padding: 0 8px; width: 220px; box-sizing: border-box"><span style="flex: 1">{b}</span>{icon("down", 14)}</span>', c, estado({"ok": "Reconocida", "off": "No se trae", "at": "La sugiere la IA"}[k], k if k != "off" else "off")] for a, b, c, k in filas], None, 42, "Columnas")
    der = panel(sw("Sugerir rubro, categoría y marca con la IA", True, "Para los productos donde falten. Las revisás antes de guardar.") + sw("Saltear los que ya están cargados", True, "Se reconocen por el código de barras.")
                + aviso("ok", "Están los dos datos obligatorios.", "«Nombre» y «Precio de venta» ya tienen su columna.") + nota("Si falta alguno, el aviso es «Falta elegir la columna de Nombre y la de Precio de venta.» y «Seguir» queda apagado.") + SP + fila(btn("Volver", "sec", None, 40), SP, btn("Seguir", "pri", None, 40), al="center"), w=420, title="Opciones")
    return IMP("Importar · columnas", 1, panel(t + nota("Las columnas se reconocen solas por el nombre; cambiá las que estén mal."), title="2 · Qué columna es cada dato") + der)


def imp_resumen(_):
    cod = tabla([("En el archivo", 100, "l"), ("Producto", None, "l"), ("Qué se hizo", 350, "l")], [["Ver1356", "VERDULERIA", estado("No se trae: lo cubre el genérico Verdulería (04)", "off")], ["Fia20", "FIAMBRERIA", estado("No se trae: lo cubre el genérico Fiambrería (01)", "off")], ["A12", "BOLSA DE HIELO", estado("Código nuevo: 20417", "at")], ["05", "PAN FRANCES", estado("Chocaba con un genérico. Código nuevo: 20418", "at")], ["110", "JAMON COCIDO PALADINI", estado("Chocaba con la balanza. Código nuevo: 20419", "at")], ["Pan07", "PANADERIA", estado("No se trae: lo cubre el genérico Panadería (02)", "info")], ["B3", "CARBON 4 KG", estado("Código nuevo: 20420", "at")], ["301", "PAPA NEGRA", estado("Chocaba con la balanza. Código nuevo: 20421", "at")], ["H01", "HUEVOS MAPLE", estado("Código nuevo: 20422", "at")]], None, 38, "Códigos cambiados")
    ia = tabla([("Producto", None, "l"), ("Rubro", 90, "l"), ("Categoría", 150, "l"), ("Marca", 90, "l"), ("", 30, "l")], [["COCA COLA 2.25L", "Almacén", "Gaseosas y aguas", "Coca-Cola", cb(True)], ["MERMELADA ARCOR DZNO 454", "Almacén", "Dulces y mermeladas", "Arcor", cb(True)], ["JAMON COCIDO PALADINI", "Fiambrería", "Fiambres", "Paladini", cb(True)], ["GALLETITAS SONRISAS 118G", "Almacén", "Galletitas", "Bagley", cb(True)], ["YERBA PLAYADITO 1KG", "Almacén", "Yerbas", "Playadito", cb(True)], ["LECHE LS 1L", "Almacén", "Lácteos", "La Serenísima", cb(True)], ["QUESO CREMOSO", "Fiambrería", "Quesos", "—", cb(True)], ["BOLSA DE HIELO", estado("No supo", "at"), "—", "—", cb(False)]], None, 36, "Sugerencias de la IA")
    izq = col_(nums_("3.874", "Productos traídos", "ok") + nums_("121", "Ya estaban: se saltearon", "info") + nums_("17", "Con problemas: no entraron", "err"), panel(cod + nota("23 códigos con letras o que chocaban. Los renumerados conservan nombre y precio; conviene imprimirles etiqueta."), title="Códigos que cambiaron · 23", right=btn("Descargar la lista", "sec", None, 30)))
    der = panel(ia + fila(btn("Aceptar las marcadas", "pri", "check", 34), btn("Revisar una por una", "sec", None, 34), al="center") + nota("La IA sugirió rubro, categoría y marca para 3.640 productos; 234 quedaron sin sugerencia y van a «Sin categoría»."), title="Rubro, categoría y marca sugeridos")
    return IMP("Importar · resumen", 3, f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{izq}</div>' + der, btn("Descargar el resumen", "sec", None, 34) + btn("Terminar", "pri", "check", 34))


def nums_(n, t, k):
    return f'<div style="flex: 1; border: 1px solid {LINE}; border-radius: 8px; background: #fff; padding: 9px 14px"><div style="font-size: 12.5px; font-weight: 700; color: {INK2}">{t}</div><div style="display: flex; align-items: baseline; gap: 8px"><span style="font-size: 26px; font-weight: 900">{n}</span>{estado("", k) if k != "ok" else ""}</div></div>'


def col_(tiles, *xs):
    return f'<div style="flex: none; display: flex; gap: 12px">{tiles}</div>' + "".join(xs)


def migracion(_):
    con = panel(aviso("info", "Para quien instala el sistema.", "Lee la base de StarPOS sin cambiarle nada.") + fila(field("PC donde está StarPOS", "192.168.0.10", fid="mh"), field("Puerto", "5432", w=100, fid="mp")) + fila(field("Base", "starpos", fid="mb"), field("Usuario", "lectura", fid="mu"), field("Clave", "••••••••", fid="mc"))
                + fila(btn("Probar la conexión", "sec"), estado("Conectado · StarPOS 4.2", "ok"), al="center") + nota("«No se pudo conectar. Revisá que la PC de StarPOS esté prendida y en la misma red.» La clave no se guarda."), title="1 · Conexión", flex="none", right=NUEVO)
    que = panel(check("Productos", True, "4.012 · con las mismas reglas de códigos que el archivo") + check("Clientes con lo que deben", True, "48 clientes · $141.550 · entra como «Saldo inicial» en cada cuenta") + check("Ventas de los últimos 90 días", True, "sirven para los más usados y la reposición; no se facturan ni entran en los informes")
                + aviso("at", "Hacelo con la caja cerrada.", "Si lo corrés dos veces, los clientes y productos que ya están se saltean.") + SP + fila(SP, btn("Traer todo", "pri", None, 40), al="center"), title="2 · Qué traer")
    res = panel(kv([("Productos traídos", "3.874"), ("Clientes traídos", "48"), ("Saldo inicial total", "$141.550"), ("Ventas leídas", "9.214"), ("Con problemas", "17")], True) + aviso("ok", "Listo. La base de StarPOS no se tocó.", "") + fila(btn("Ver los 17 problemas", "sec"), btn("Descargar el resumen", "sec"), al="center") + SP, w=420, title="3 · Resultado")
    return G("Traer todo desde la base de StarPOS", "Productos", "Productos", f'<span style="margin-left: 8px; font-size: 14px; font-weight: 600; color: {INK2}">Traer todo desde la base de StarPOS</span>{SP}', f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px">{con}{que}</div>' + res)


def impuestos(_):
    m = modal("Impuestos del costo", fila(field("Costo que te pasó el proveedor", "2.480", suffix="$", fid="ic")) + f'<div>{radio("Falta sumar impuestos", True, "el proveedor te pasó el precio sin IVA")}{radio("Ya es el precio final", False, "no se le suma nada")}</div>'
              + fila(sel("IVA", "21 %"), field("Otros impuestos", "0", suffix="%", fid="io")) + nota("IVA: 21 %, 10,5 % o sin IVA. Los dos porcentajes se calculan sobre el precio del proveedor, sin IVA.")
              + kv([("Precio del proveedor", "$2.480"), ("IVA 21 %", "+ $520,80"), ("Otros impuestos 0 %", "+ $0"), ("Costo final, el que se guarda", "$3.000,80")], True), SP + btn("Volver", "sec") + btn("Usar este costo", "pri", "check"), 480, "Coca-Cola 2,25 L")
    hist = tabla([("Fecha", 80, "l"), ("Costo final", 110, "r"), ("Cambio", 80, "r"), ("De dónde salió", None, "l"), ("Quién", 80, "l")], [["15/12", "<b>$3.000,80</b>", "+6,9 %", "Compra a Distribuidora Sur · A 0012-00045871", "Carlos"], ["08/11", "$2.807,20", "+7,4 %", "Compra a Distribuidora Sur", "Carlos"], ["12/10", "$2.613,60", "+8,0 %", "Compra a Distribuidora Sur", "Carlos"], ["20/08", "$2.420", "+5,3 %", "Cambio a mano en la ficha", "Carlos"], ["02/07", "$2.299", "—", "Traído de StarPOS", "Sistema"]], 0, 38, "Historial del costo")
    stock = modal("Stock de Coca-Cola 2,25 L", f'<div>{radio("Como diga su categoría", False, "Gaseosas y aguas: se controla")}{radio("Controlar siempre", True)}{radio("No controlar", False, "no descuenta ni avisa faltantes")}</div>' + nota("Con el control de stock apagado en Configuración, esto no tiene efecto."), SP + btn("Volver", "sec") + btn("Guardar", "pri", "check"), 400)
    fondo = panel(fila(seg(["Precio", "Costo"], 1, True), SP, al="center") + hist + nota("El costo lo ve solo el Dueño. Cada compra que cambia el costo queda acá."), title="Coca-Cola 2,25 L · historial")
    return G("Impuestos del costo, historial del costo y stock", "Productos", "Productos", "", fondo, m + stock)


GRUPOS = [
    ("Devoluciones y notas de crédito", [("Nota-de-credito-de-una-venta", nc_venta), ("Devolver-fiado-y-anular", dev_fiado)]),
    ("Traer productos de StarPOS", [("Importar-archivo", imp_archivo), ("Importar-columnas", imp_columnas), ("Importar-resumen", imp_resumen)]),
    ("Costo del producto", [("Impuestos-historial-y-stock", impuestos)]),
]
