// Textos del botón «Exportar a la balanza» (10.4, ADR 0028). Funciones puras.
// T-PC4-01, tanda 3.

export interface ResultadoExportacionPLU {
  archivo: string
  cantidad: number
  sinPrecio: number
  formato: string
  cambiado: boolean
}

export const TEXTO_BOTON_EXPORTAR_PLU = 'Exportar a la balanza'
export const MENSAJE_PLU_AL_DIA = 'La balanza ya estaba al día.'

export function mensajeExportacionPLU(r: ResultadoExportacionPLU): { principal: string; detalle: string | null; aviso: string | null } {
  const principal = r.cambiado ? `Se ${r.cantidad === 1 ? 'exportó 1 producto' : `exportaron ${r.cantidad} productos`}.` : MENSAJE_PLU_AL_DIA
  const detalle = r.cambiado ? `Archivo: ${r.archivo}` : null
  const aviso =
    r.sinPrecio > 0
      ? r.sinPrecio === 1
        ? '1 pesable sin precio por kilo no se exportó.'
        : `${r.sinPrecio} pesables sin precio por kilo no se exportaron.`
      : null
  return { principal, detalle, aviso }
}

/** El renglón del archivo en Configuración: sin su nombre ni su ruta (propuesta 0161, punto 30). */
export function textoArchivoBalanza(productos: number, cuando: string): string {
  return `${productos} ${productos === 1 ? 'producto' : 'productos'} · actualizado ${cuando}.`
}
