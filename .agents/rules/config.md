---
trigger: glob
description: Reglas al tocar configuración y atajos
globs: "config/**"
---

# Configuración

- `config/features.json` y `config/atajos.json` son los valores por defecto (documento maestro 10.5 y sección 5). En producción la vigente está en `/var/lib/pos/config/`.
- Un cambio de atajos actualiza la ayuda `H`; las teclas de etapas posteriores quedan deshabilitadas.
- Cambiar configuración en runtime pide PIN del Dueño y queda auditado (RN-21).
- Nunca guardar secretos en `config/`.
