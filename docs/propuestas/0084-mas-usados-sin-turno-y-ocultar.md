# Propuesta 0084 — «Más usados»: verlos sin turno y poder ocultarlos

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: lienzo «POS desde cero», láminas C-Sin-turno y H-Caja-y-teclas (T-NUE-14)
- Secciones del documento maestro: RF-63

## Motivo

Con la caja cerrada la lámina muestra los productos rápidos, apagados. En Configuración hay una llave «Mostrar los más usados en la caja».

## Cambios

### RF-63

Texto actual:

```text
la ventana es móvil: los últimos `mas_usados.dias` días (7, es decir 168 h) antes de la apertura del turno; la lista se fija al abrir y queda igual hasta la próxima apertura.
```

Texto propuesto:

```text
la ventana es móvil: los últimos `mas_usados.dias` días (7, es decir 168 h) antes de la apertura del turno; la lista se fija al abrir y queda igual hasta la próxima apertura. Sin turno abierto el panel se puede leer: muestra, sin poder usarse, la lista que tendría la apertura en ese momento, sin guardar nada. El Dueño puede ocultar la pestaña (`mas_usados.ocultar`).
```

## Qué no cambia

- La lista sigue fijándose al abrir el turno. No se puede vender sin turno (RF-20).
