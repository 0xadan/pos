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
export const MENSAJE_PLU_AL_DIA = 'El archivo ya estaba al día.'

export function mensajeExportacionPLU(r: ResultadoExportacionPLU): { principal: string; aviso: string | null } {
  const principal = r.cambiado
    ? `Listo: ${r.cantidad === 1 ? 'se exportó 1 pesable' : `se exportaron ${r.cantidad} pesables`} a ${r.archivo}.`
    : MENSAJE_PLU_AL_DIA
  const aviso =
    r.sinPrecio > 0
      ? r.sinPrecio === 1
        ? '1 pesable sin precio por kilo no se exportó.'
        : `${r.sinPrecio} pesables sin precio por kilo no se exportaron.`
      : null
  return { principal, aviso }
}
