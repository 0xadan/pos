"""Configuración › Asistente e IA: elegir el modelo de la IA (T-NUE-156, RF-82), a 1920.

Propuesta del 2026-12-31. Falta la aprobación del Dueño.
Base: project/H-Asistente-e-IA-1920 (src/config.py, ia) y cómo está hoy la sección en la app.

Uso: python3 -B gen.py   (escribe project/H-Modelo-IA-*.dc.html)
Usa las piezas del lienzo (../src) sin tocarlas. Ver: make lienzo LIENZO=<esta carpeta> PANTALLAS="…".
"""
import os, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(AQUI, "..", "src"))
from gestion import *  # noqa: E402  piezas del lienzo
from caja import anot  # noqa: E402
from config import sw  # noqa: E402

SECS = ["Local y equipos", "Caja y teclas", "Fiado, precios y stock", "Cuentas de cobro", "Facturación y tope", "Usuarios y PIN", "Dispositivos", "Copias de seguridad", "Asistente e IA", "Diagnóstico"]
MARCA = {3: ("1", "err"), 4: ("1", "at"), 7: ("1", "at")}
APAGADO = f"background: {BG}; color: {INK2}; border: 1px dashed {BORDE}"
GIRA = f'<span style="flex: none; width: 14px; height: 14px; border: 2px solid {NAVY}; border-right-color: transparent; border-radius: 50%"></span>'

ORIGINAL_TEXTO, ORIGINAL_IMAGEN = "gemini-3.5-flash-lite", "gemini-nano-banana-3"
EN_USO_TEXTO = "gemini-3.5-flash"
DE_TEXTO = [("Gemini 3.5 Flash", "gemini-3.5-flash"), ("Gemini 3.5 Flash-Lite", "gemini-3.5-flash-lite"), ("Gemini 3.5 Pro", "gemini-3.5-pro"),
            ("Gemini 3 Flash", "gemini-3-flash"), ("Gemini 3 Flash-Lite", "gemini-3-flash-lite"), ("Gemini 3 Pro", "gemini-3-pro")]


def subnav(i):
    out = ""
    for k, t in enumerate(SECS):
        st = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}; font-weight: 700" if k == i else "font-weight: 500"
        m = estado(*MARCA[k]) if k in MARCA else ""
        out += f'<a href="#" style="display: flex; align-items: center; gap: 8px; height: 38px; padding: 0 12px; border-radius: 6px; font-size: 13.5px; color: {INK}; text-decoration: none; {st}"><span style="flex: 1; {NW}">{t}</span>{m}</a>'
    return panel(f'<nav aria-label="Configuración" style="display: flex; flex-direction: column; gap: 2px">{out}</nav>{SP}' + nota("Guardar cualquier cambio pide el PIN del Dueño y queda registrado."), w=230, pad=8)


def marco(titulo, content, flota="", modal_html=None):
    """Igual que gestion.G + config.C, con «Dispositivos» en el menú. `flota` va encima del contenido (la lista abierta)."""
    r = rail("Configuración", 1536, True).replace("Ana · Cajero", "Carlos · Dueño").replace("Turno desde las 08:02", "Turno de Ana desde las 08:02")
    tapa = f'<div style="position: absolute; inset: 0; background: rgba(20, 32, 46, .55); display: flex; align-items: center; justify-content: center">{modal_html}</div>' if modal_html else ""
    g = btn("Guardar", "pri", "check", 34, APAGADO)
    body = (f'{r}<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; position: relative">{header("Configuración", SP + g)}'
            f'<div style="flex: 1; min-height: 0; display: flex; gap: 12px; padding: 12px">{subnav(8)}{content}</div>{flota}{tapa}</div>')
    return page(f"Configuración · Asistente e IA · {titulo} · 1920", 1536, body, BG, INK, h=864, zoom=1.25)


def col(*xs, flex="1", w=None):
    ws = f"flex: none; width: {w}px" if w else f"flex: {flex}; min-width: 0"
    return f'<div style="{ws}; min-height: 0; display: flex; flex-direction: column; gap: 12px">{"".join(xs)}</div>'


def campo(rotulo, valor, foco=False, abierto=False, apagado=False, fid="m", mal=False):
    """Campo de texto con la flecha de la lista pegada (Campo + `junto`). Siempre se puede escribir."""
    borde = f"border: 1px solid {NAVY}; box-shadow: 0 0 0 1px {NAVY}" if foco else f"border: 1px solid {RED}; box-shadow: inset 0 0 0 1px {RED}" if mal else f"border: 1px solid {BORDE}"
    fondo = BG if apagado else SURF
    cursor = f'<span style="flex: none; width: 1.5px; height: 17px; background: {NAVY}; margin-left: 1px"></span>' if foco else ""
    flecha = (f'<button type="button" aria-label="Ver la lista de modelos" aria-expanded="{"true" if abierto else "false"}"{" disabled" if apagado else ""} '
              f'style="flex: none; width: 34px; height: 100%; border: 0; border-left: 1px solid {LINE}; border-radius: 0 5px 5px 0; background: {SEL if abierto else "transparent"}; color: {NAVY if abierto else INK2}; display: flex; align-items: center; justify-content: center">{icon("down", 15)}</button>')
    return (f'<div style="flex: 1 1 0; min-width: 0; display: flex; flex-direction: column; gap: 3px"><label for="{fid}" style="font-size: 12px; font-weight: 600; color: {INK2}; {NW}">{rotulo}</label>'
            f'<span style="height: 34px; {borde}; border-radius: 6px; background: {fondo}; display: flex; align-items: center; overflow: hidden">'
            f'<span id="{fid}" role="combobox" aria-label="{rotulo}" style="flex: 1; min-width: 0; display: flex; align-items: center; padding: 0 10px; font-size: 14px; font-weight: 500; {"color: " + INK2 + ";" if apagado else ""} white-space: nowrap; overflow: hidden">{valor}{cursor}</span>{flecha}</span></div>')


def linea(kind, t):
    """Resultado en el renglón de los botones: ícono y palabra (pieza Estado), hasta dos renglones."""
    c, ic = {"ok": (GREEN, "check"), "err": (RED, "alert")}[kind]
    return f'<span role="{"alert" if kind == "err" else "status"}" style="flex: 1; min-width: 0; display: flex; align-items: center; gap: 6px; color: {c}; font-weight: 600; font-size: 13.5px; line-height: 1.3"><span style="flex: none; display: flex">{icon(ic, 16)}</span><span>{t}</span></span>'


def modelos(texto=EN_USO_TEXTO, imagen=ORIGINAL_IMAGEN, cambio=False, foco=None, abierto=None, resultado="", ocupado=False, mal=None):
    hay_original = (texto, imagen) != (ORIGINAL_TEXTO, ORIGINAL_IMAGEN) or cambio
    campos = fila(campo("Modelo de texto", texto, foco == "texto", abierto == "texto", ocupado, "mt", mal == "texto"),
                  campo("Modelo de imágenes", imagen, foco == "imagen", abierto == "imagen", ocupado, "mi"), gap=8)
    g = btn("Probar y guardar", "pri", "check", 36, "" if cambio and not ocupado else APAGADO)
    o = btn("Volver al original", "sec", None, 36, f"border: 1px solid {BORDE}" if hay_original and not ocupado else APAGADO)
    return campos + fila(g, o, resultado, al="center")


def clave_y_modelos(**kw):
    c = (aviso("ok", "La clave de la IA está cargada.", "Se cargó el 10/12.")
         + fila(btn("Cambiar la clave", "sec", "lock", 36, f"border: 1px solid {BORDE}"), btn("Borrar la clave", "danger", None, 36, "border: 1px solid #D9A19C"), al="center")
         + modelos(**kw) + nota("La clave y los modelos son de Google (Gemini)."))
    return panel(c, title="Clave y modelos", flex="none")


def menu(cuerpo, de="texto"):
    """Desplegable de la lista (pieza Menu), debajo del campo que la abrió."""
    x = 267 if de == "texto" else 593
    return (f'<div role="listbox" aria-label="Modelos de {de}" style="position: absolute; left: {x}px; top: 498px; width: 360px; max-height: 284px; overflow: hidden; background: #fff; border: 1px solid {BORDE}; border-radius: 6px; padding: 4px 0">{cuerpo}</div>')


def opcion(nombre, ident, en_uso=False, encima=False):
    fondo = f"background: {INFO};" if encima else ""
    marca = f'<span style="flex: none; display: inline-flex; align-items: center; gap: 4px; color: {GREEN}; font-weight: 600; font-size: 12.5px">{icon("check", 13)}En uso</span>' if en_uso else ""
    return (f'<a href="#" role="option" aria-selected="{"true" if en_uso else "false"}" style="display: flex; align-items: center; gap: 8px; height: 34px; padding: 0 12px; text-decoration: none; color: {INK}; font-size: 13.5px; {fondo}">'
            f'<span style="font-weight: {700 if en_uso else 500}; white-space: nowrap">{nombre}</span><span style="flex: 1; min-width: 0; color: {INK2}; font-size: 12.5px; {NW}">{ident}</span>{marca}</a>')


def pantalla(titulo, notas, flota="", modal_html=None, **kw):
    a = panel(sw("Funciones con inteligencia artificial", True, "Lectura de boletas y listas, quitar el fondo de las fotos y el asistente.")
              + sw("Asistente de consultas", True, "Solo para el Dueño. Lee tus datos y arma borradores; nunca cambia nada solo.")
              + aviso("info", "Qué sale de tu PC:", "tu pregunta y los datos que hacen falta para responderla (ventas, costos, márgenes), solo cuando preguntás. Las fotos de boletas, solo cuando tocás «Leer boleta»."), title="Prender y apagar", flex="none")
    cu = panel(tabla([("Qué", None, "l"), ("Usado", 90, "r"), ("Tope", 90, "r")], [["Consultas al asistente", "12", "30"], ["Boletas leídas", "1", "30"], ["Listas de precios leídas", "0", "30"], ["Fotos sin fondo", "3", "30"]], None, 36, "Uso de hoy"), title="Uso y topes", flex="none")
    lado = panel("".join(notas) + SP, title="Otros estados", w=440)
    return marco(titulo, col(a, clave_y_modelos(**kw), cu) + lado, flota, modal_html)


def tit(t):
    return f'<div style="font-size: 12px; font-weight: 700; color: {INK2}">{t}</div>'


def normal(_):
    n = [tit("Ya está en el original"),
         fila(btn("Probar y guardar", "pri", "check", 36, APAGADO), btn("Volver al original", "sec", None, 36, APAGADO), al="center"),
         anot("Lo nuevo es el renglón de los dos campos y el de los dos botones, dentro del panel que hoy se llama «Clave». Los campos muestran el modelo en uso y siempre se pueden escribir. "
              "«Probar y guardar» se prende cuando cambia un campo; «Volver al original» está apagado si los dos ya son los originales. "
              "El «Guardar» de arriba sigue siendo solo de las llaves. El resultado sale al lado de los botones: no se mueve nada."),
         anot("Si la clave falta, no se lee o Google la rechazó, el aviso y los botones de la clave son los de hoy y los campos quedan igual.")]
    return pantalla("Modelo", n)


def lista_cargando(_):
    c = f'<div role="status" style="display: flex; align-items: center; gap: 10px; height: 34px; padding: 0 12px; font-size: 13.5px; color: {INK2}">{GIRA}Buscando los modelos…</div>'
    n = [anot("La lista se le pide a Google recién al tocar la flecha (o Alt + ↓ en el campo). Mientras llega se puede seguir escribiendo; Esc la cierra.")]
    return pantalla("Modelo · lista cargando", n, menu(c), foco="texto", abierto="texto")


def lista(_):
    ops = "".join(opcion(n, i, i == EN_USO_TEXTO, i == "gemini-3.5-pro") for n, i in DE_TEXTO)
    n = [anot("Cada campo abre su lista: la de texto o la de imágenes. Flechas y Enter, o clic, para elegir: el nombre pasa al campo y la lista se cierra. "
              "Escribir en el campo deja solo los que coinciden. Con más de 8 se desplaza adentro. El modelo en uso lleva la tilde y «En uso»."),
         tit("Ninguno coincide con lo escrito"),
         f'<div style="border: 1px solid {BORDE}; border-radius: 6px; padding: 4px 0"><div style="display: flex; align-items: center; height: 34px; padding: 0 12px; font-size: 13.5px; color: {INK2}">Ninguno de la lista se llama así.</div></div>']
    return pantalla("Modelo · lista abierta", n, menu(ops), foco="texto", abierto="texto")


def falla(t, accion="Reintentar", ic="wifi"):
    b = f'<span style="display: inline-flex">{btn(accion, "sec", None, 28, f"border: 1px solid {BORDE}")}</span>' if accion else ""
    return f'<div role="status" style="display: flex; align-items: center; gap: 8px; min-height: 34px; padding: 4px 8px 4px 12px; font-size: 13.5px; color: {INK2}"><span style="flex: none; display: flex">{icon(ic, 16)}</span><span style="flex: 1; min-width: 0">{t}</span>{b}</div>'


def a_mano(_):
    c = falla("Sin internet. Escribí el nombre.")
    n = [tit("Sin clave"),
         f'<div style="border: 1px solid {BORDE}; border-radius: 6px; padding: 4px 0">{falla("Falta cargar la clave. Escribí el nombre.", None, "lock")}</div>',
         tit("Cualquier otra falla"),
         f'<div style="border: 1px solid {BORDE}; border-radius: 6px; padding: 4px 0">{falla("No se pudo ver la lista. Escribí el nombre.", ic="alert")}</div>',
         anot("La lista no llegó, pero el campo se escribe igual y «Probar y guardar» se prende. El ícono es el de «Sin internet» de siempre. "
              "«Volver al original» anda sin internet.")]
    return pantalla("Modelo · sin internet, a mano", n, menu(c), texto="gemini-3.5-pro", cambio=True, foco="texto", abierto="texto")


def ventana(probando=False):
    if probando:
        pie = f'<span role="status" style="display: flex; align-items: center; gap: 8px; font-size: 12.5px; color: {INK2}">{GIRA}Puede tardar hasta un minuto.</span>' + SP + btn("Volver", "sec", None, 34, APAGADO) + btn("Probando…", "pri", None, 34, APAGADO)
    else:
        pie = SP + btn("Volver", "sec") + btn("Probar y guardar", "pri", "check")
    cuerpo = (f'<p style="margin: 0; font-size: 13.5px">Modelo de texto: <b>gemini-3.5-pro</b></p>' + pin_row("Pide el PIN del Dueño y queda registrado."))
    return modal("Cambiar el modelo de la IA", cuerpo, pie, 460)


def pin(_):
    n = [anot("«Probar y guardar» abre la ventana del PIN de siempre. Dice solo lo que cambia: un renglón por campo cambiado. "
              "PIN equivocado: «Ese PIN no es el del Dueño. Te quedan 3 intentos.»"),
         anot("«Volver al original» abre la misma ventana con el título «Volver al modelo original», los dos nombres originales y el botón «Volver al original». No prueba nada: anda sin internet.")]
    return pantalla("Modelo · PIN", n, modal_html=ventana(), texto="gemini-3.5-pro", cambio=True)


def probando(_):
    n = [anot("Con el PIN bien, la misma ventana queda esperando mientras se prueba el modelo (hasta unos 45 segundos). No se puede cerrar ni mandar dos veces. "
              "Si sale bien o mal, se cierra sola y el resultado queda al lado de los botones.")]
    return pantalla("Modelo · probando", n, modal_html=ventana(True), texto="gemini-3.5-pro", cambio=True, ocupado=True)


def guardado(_):
    n = [tit("Después de «Volver al original»"),
         fila(linea("ok", "Listo. Volvió el modelo original."), al="center"),
         anot("Vale desde ese momento, sin reiniciar. El resultado se va solo a los 6 segundos, como los demás «Guardado»."),]
    return pantalla("Modelo · guardado", n, texto="gemini-3.5-pro", resultado=linea("ok", "Guardado. Ya se usa el modelo nuevo."))


def error(_):
    otros = ["El modelo de texto no existe. No se cambió nada.", "El modelo de imágenes no existe. No se cambió nada.", "Ese modelo de imágenes no sirve para el sistema. No se cambió nada.",
             "Sin conexión con la IA no se puede probar el modelo. No se cambió nada.", "No se pudo probar el modelo. No se cambió nada.",
             "Google no acepta más pedidos por ahora. No se cambió nada; probá más tarde.", "Ya se está probando un modelo. Esperá que termine.", "Ese nombre de modelo no es válido."]
    n = [tit("Los otros mensajes, en el mismo lugar")] + [fila(linea("err", t), al="center") for t in otros] + [
        anot("El error queda hasta el próximo intento. Los campos conservan lo escrito para corregirlo, y el campo del modelo que falló lleva el borde rojo.")]
    return pantalla("Modelo · error", n, texto="gemini-3.5-pro-vision", cambio=True, resultado=linea("err", "Ese modelo de texto no sirve para el sistema. No se cambió nada."), mal="texto")


LAMINAS = [("Modelo-IA", normal), ("Modelo-IA-lista-cargando", lista_cargando), ("Modelo-IA-lista", lista), ("Modelo-IA-a-mano", a_mano),
           ("Modelo-IA-pin", pin), ("Modelo-IA-probando", probando), ("Modelo-IA-guardado", guardado), ("Modelo-IA-error", error)]

if __name__ == "__main__":
    os.makedirs(os.path.join(AQUI, "project"), exist_ok=True)
    for nombre, fn in LAMINAS:
        html = fn(1920).replace("</title>", " · propuesta 2026-12-31, sin aprobar</title>", 1)
        open(os.path.join(AQUI, "project", f"H-{nombre}-1920.dc.html"), "w", encoding="utf-8").write(html)
    print(len(LAMINAS), "láminas")
