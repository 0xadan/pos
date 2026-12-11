// Lógica pura de la pantalla de datos fiscales (RF-09, ADR 0028).
// STUB de la tanda 3 (pruebas rojas): dev-frontend lo implementa.
import type { CertificadoFiscal, DatosFiscales } from './fiscalApi'

export type NivelAlerta = 'ninguna' | 'ambar' | 'rojo' | 'gris'

export interface AlertaCertificado {
  nivel: NivelAlerta
  texto: string
}

export interface FormFiscal {
  domicilio: string
  inicioActividades: string
  iibb: string
  puntoVenta: string
  categoria: string
}

export type ValidacionFiscal =
  | { ok: true; datos: DatosFiscales }
  | { ok: false; errores: Partial<Record<keyof FormFiscal, string>> }

export type LecturaPEM = { ok: true; pem: string } | { ok: false; error: string }

export function alertaCertificado(_c: CertificadoFiscal): AlertaCertificado {
  return { nivel: 'ninguna', texto: '' }
}

export function etiquetaEntorno(_entorno: string): string {
  return ''
}

export function validarFormFiscal(_f: FormFiscal): ValidacionFiscal {
  return { ok: true, datos: { domicilio: '', inicioActividades: '', iibb: '', puntoVenta: null, categoria: '' } }
}

export function leerPEM(_texto: string, _tipo: 'certificado' | 'clave'): LecturaPEM {
  return { ok: true, pem: '' }
}
