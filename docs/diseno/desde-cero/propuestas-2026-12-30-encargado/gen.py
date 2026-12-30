"""Configuración › Usuarios y PIN con el Encargado y la vista simple (T-AND1-04, RF-26, RF-99, RN-30), a 1920 como la lámina de base.

aprobada por delegación 2026-12-30. Parte de H-Usuarios-y-PIN-1920 y H-Usuario-nuevo-y-PIN-1920 (src/config.py: usuarios_c y usuario_nuevo).

Uso: python3 -B gen.py   (escribe project/H-Usuarios-*.dc.html)
Usa las piezas del lienzo (../src) sin tocarlas. Ver: make lienzo LIENZO=<esta carpeta> PANTALLAS="…".
"""
import os, sys
AQUI = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(AQUI, "..", "src"))
from gestion import *  # noqa: E402  piezas del lienzo
from caja import anot  # noqa: E402
from cobro import opcion  # noqa: E402
from config import sw, pinbox  # noqa: E402

SECS = ["Local y equipos", "Caja y teclas", "Fiado, precios y stock", "Cuentas de cobro", "Facturación y tope", "Usuarios y PIN", "Dispositivos", "Copias de seguridad", "Asistente e IA", "Diagnóstico"]
MARCA = {3: ("1", "err"), 4: ("1", "at"), 7: ("1", "at")}


def subnav(i):
    out = ""
    for k, t in enumerate(SECS):
        st = f"background: {SEL}; box-shadow: inset 4px 0 0 {NAVY}; font-weight: 700" if k == i else "font-weight: 500"
        m = estado(*MARCA[k]) if k in MARCA else ""
        out += f'<a href="#" style="display: flex; align-items: center; gap: 8px; height: 38px; padding: 0 12px; border-radius: 6px; font-size: 13.5px; color: {INK}; text-decoration: none; {st}"><span style="flex: 1; {NW}">{t}</span>{m}</a>'
    return panel(f'<nav aria-label="Configuración" style="display: flex; flex-direction: column; gap: 2px">{out}</nav>{SP}' + nota("Guardar cualquier cambio pide el PIN del Dueño y queda registrado."), w=230, pad=8)


def marco(w, titulo, content, modal_html=None):
    """Igual que gestion.G + config.C, con el ancho como dato: 1920 (1536 al 125 %) o 1366."""
    lw, lh, z = (1536, 864, 1.25) if w == 1920 else (1366, 768, 1)
    r = rail("Configuración", lw, True).replace("Ana · Cajero", "Carlos · Dueño").replace("Turno desde las 08:02", "Turno de Ana desde las 08:02")
    tapa = f'<div style="position: absolute; inset: 0; background: rgba(20, 32, 46, .55); display: flex; align-items: center; justify-content: center">{modal_html}</div>' if modal_html else ""
    body = (f'{r}<div style="flex: 1; min-width: 0; display: flex; flex-direction: column; position: relative">{header("Configuración", SP)}'
            f'<div style="flex: 1; min-height: 0; display: flex; gap: 12px; padding: 12px">{subnav(5)}{content}</div>{tapa}</div>')
    return page(f"Configuración · {titulo} · {w}", lw, body, BG, INK, h=lh, zoom=z)


def col(*xs, flex="1", w=None):
    ws = f"flex: none; width: {w}px" if w else f"flex: {flex}; min-width: 0"
    return f'<div style="{ws}; min-height: 0; display: flex; flex-direction: column; gap: 12px">{"".join(xs)}</div>'


def acciones(*bs):
    return f'<span style="display: inline-flex; gap: 6px">{"".join(bs)}</span>'


B_PIN = btn("Cambiar el PIN", "sec", None, 28)
B_BAJA = btn("Dar de baja", "danger", None, 28)
#          nombre, es, estado, entró, vista simple, acciones
FILAS = [("Carlos", "Dueño", ("Activo", "ok"), "Hoy 17:40", False, B_PIN),
         ("Ana", "Cajero", ("Activo", "ok"), "Hoy 08:02", False, acciones(B_PIN, B_BAJA)),
         ("Marta", "Encargado", ("Activo", "ok"), "Hoy 10:24", True, acciones(B_PIN, B_BAJA)),
         ("Lucía", "Cajero", ("Bloqueada", "err"), "21/12 19:55", False, acciones(btn("Desbloquear", "sec", "lock", 28), B_PIN)),
         ("Marcos", "Cajero", ("De baja", "off"), "02/09", False, btn("Reactivar", "sec", None, 28))]


def vista_simple(marta=True):
    """Una llave por persona activa, todas a la vista: no hace falta elegir la fila."""
    llaves = "".join(f'<div style="min-width: 0">{sw(n, on)}</div>' for n, on in (("Carlos", False), ("Ana", False), ("Marta", marta), ("Lucía", False)))
    return (sec("Vista simple del celular")
            + f'<div role="group" aria-label="Vista simple del celular" style="display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 4px 16px">{llaves}</div>'
            + nota("Botones y letra grandes. No cambia lo que cada uno puede hacer. Prenderla o apagarla pide el PIN del Dueño."))


def lista(elegida, marta=True, extra=""):
    t = tabla([("Usuario", 70, "l"), ("Es", 84, "l"), ("Estado", None, "l"), ("Entró", 88, "l"), ("", 252, "r")],
              [[f"<b>{n}</b>" if i == elegida else n, e, estado(*st), en, ac] for i, (n, e, st, en, v, ac) in enumerate(FILAS)], elegida, 44, "Usuarios")
    return panel(aviso("err", "Lucía está bloqueada hasta las 20:12.", "Puso mal el PIN 5 veces. Se desbloquea sola a los 5 minutos, o ya mismo con «Desbloquear» y tu PIN.")
                 + t + fila(btn("Usuario nuevo", "sec", "plus", 34))
                 + nota("El PIN tiene de 4 a 8 números. Nadie puede ver el PIN de otro: solo cambiarlo. Los usuarios no se borran, se dan de baja.")
                 + vista_simple(marta) + extra, title="Quiénes usan el sistema")


PUEDE_ENC = [("Ver y comparar precios y costos", 1), ("Cargar productos, con su costo", 1), ("Cambiar un precio de venta", 1), ("Imprimir etiquetas y carteles", 1),
             ("Armar ofertas y pedidos, en borrador", 1), ("Anotar faltantes", 1), ("Activar una oferta o mandar un pedido", 0), ("Cambiar un costo o dar de baja", 0),
             ("Vender, cobrar y la caja", 0), ("Ganancias, ventas, clientes y cierres", 0), ("Configuración", 0)]


def derecha():
    t = tabla([("", None, "l"), ("Encargado", 84, "l")], [[a, estado("Sí", "ok") if v else estado("No", "off")] for a, v in PUEDE_ENC], None, 34, "Lo que puede un encargado")
    return col(panel(aviso("info", "Marta usa solo el celular.", "No aparece al cambiar de operador en la caja y su PIN no sirve acá.")
                     + t + nota("Nada de esto se habilita con el PIN del Dueño. Un encargado no tiene permisos para prender o apagar."), title="Igual para todos los encargados"), w=400)


N_LISTA = ("Con un cajero elegido, la columna de la derecha es la de la lámina aprobada (H-Usuarios-y-PIN-1920), sin cambios. La llave de quien está de baja no aparece. "
           "Un encargado se desbloquea, se da de baja y se reactiva igual que un cajero.")


def con_encargado(w):
    return marco(w, "Usuarios y PIN con un encargado", col(lista(2, extra=anot(N_LISTA))) + derecha())


def alta(w):
    quien = (f'<div><div style="font-size: 12px; font-weight: 600; color: {INK2}; margin-bottom: 3px">Qué es</div><div role="radiogroup" aria-label="Qué es" style="display: flex; gap: 8px">'
             + "".join(f'<div style="flex: 1; min-width: 0; display: flex; flex-direction: column">{o}</div>' for o in (opcion("Cajero", "Usa la caja y el celular.", False), opcion("Encargado", "Usa solo el celular.", True))) + '</div></div>')
    cuerpo = (field("Nombre", "Elsa", fid="un") + quien
              + f'<div style="display: flex; gap: 24px">{pinbox("PIN", 4)}{pinbox("Repetí el PIN", 4)}</div>'
              + aviso("info", "Entra con la vista simple prendida.", "Se apaga después, desde la lista.")
              + pin_row("Crear un usuario pide el PIN del Dueño.")
              + anot("Reemplaza al desplegable «Qué puede» de la lámina aprobada. Con «Cajero» elegido no aparece el aviso azul. No se cambia después: un cajero no pasa a encargado ni al revés. Errores: «Los dos PIN no coinciden.» · «Ese PIN ya lo usa otra persona. Elegí otro.» · «Ya hay alguien con ese nombre.»"))
    m = modal("Usuario nuevo", cuerpo, SP + btn("Volver", "sec") + btn("Crear el usuario", "pri", "check"), 500)
    return marco(w, "Usuario nuevo cajero o encargado", col(lista(2)) + derecha(), m)


def pin_vista(w):
    cuerpo = (f'<p style="margin: 0; font-size: 13.5px">Marta va a ver la app del celular con el menú de siempre. Puede hacer lo mismo que ahora.</p>'
              + pin_row()
              + anot("Para prenderla, el título es «Prender la vista simple de Ana», el texto «Ana va a ver botones y letra grandes. Puede hacer lo mismo que ahora.» y el botón «Prender». Rige la próxima vez que el celular abra la app o cambie de persona. PIN equivocado: «Ese PIN no es el del Dueño. Te quedan 3 intentos.» Si falla: «No se pudo guardar. Probá de nuevo.» «Volver» deja la llave como estaba."))
    m = modal("Apagar la vista simple de Marta", cuerpo, SP + btn("Volver", "sec") + btn("Apagar", "pri", "check"), 460)
    return marco(w, "Usuarios y PIN apagar la vista simple", col(lista(2)) + derecha(), m)


LAMINAS = [("Usuarios-encargado", con_encargado), ("Usuario-nuevo-encargado", alta), ("Usuarios-vista-simple-PIN", pin_vista)]

if __name__ == "__main__":
    os.makedirs(os.path.join(AQUI, "project"), exist_ok=True)
    for nombre, fn in LAMINAS:
        for w in (1920,):
            html = fn(w).replace("</title>", " · aprobada por delegación 2026-12-30</title>", 1)
            open(os.path.join(AQUI, "project", f"H-{nombre}-{w}.dc.html"), "w", encoding="utf-8").write(html)
    print(len(LAMINAS), "láminas")
