// STUB T-PC3-05 tanda 3 (QA): contrato de la lógica pura de validación fiscal del cobro.
// dev-frontend: mover estas funciones a lib/cobro.ts, cambiar el import de cobro.test.ts
// a './cobro' y borrar este archivo.
export interface AptitudCuenta {
  id: number
  apta: boolean
  faltantes: number[]
}
export interface RubroNombre {
  id: number
  nombre: string
}
export type ResultadoDocumento =
  | { valido: true; docTipo: 80 | 86 | 96; docNro: string }
  | { valido: false; mensaje: string }

/** Primera cuenta apta de las ofrecidas (en su orden); null si ninguna. */
export function cuentaPreseleccionada(
  _ofrecidas: ReadonlyArray<{ id: number }>,
  _aptitud: readonly AptitudCuenta[],
): number | null {
  throw new Error('no implementado: cuentaPreseleccionada')
}

/** Aviso con los nombres de los rubros que faltan; null si no falta ninguno. */
export function avisoRubro(_faltantes: readonly number[], _rubros: readonly RubroNombre[]): string | null {
  throw new Error('no implementado: avisoRubro')
}

/** RN-09: el monto del comprobante (con recargo) igual o superior al tope exige receptor; tope 0 = nunca. */
export function exigeReceptor(_montoComprobanteCentavos: number, _topeCentavos: number): boolean {
  throw new Error('no implementado: exigeReceptor')
}

/** DNI (96): 7 u 8 dígitos. CUIT (80) / CUIL (86): 11 dígitos con dígito verificador. Acepta guiones y espacios. */
export function validarDocumento(_tipo: 80 | 86 | 96, _nro: string): ResultadoDocumento {
  throw new Error('no implementado: validarDocumento')
}
