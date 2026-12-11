// Cliente HTTP de los datos fiscales y certificados por CUIT (RF-09, RN-21).
// STUB de la tanda 3 (pruebas rojas): dev-frontend lo implementa.
import type { Api } from './api'

export type EstadoCertificado = 'SIN_CERTIFICADO' | 'VIGENTE' | 'POR_VENCER' | 'VENCIDO'

export interface CertificadoFiscal {
  estado: EstadoCertificado
  vence: string | null
  diasRestantes: number
  huella: string
}

export interface DatosFiscales {
  domicilio: string
  inicioActividades: string
  iibb: string
  puntoVenta: number | null
  categoria: string
}

export interface CuitFiscal extends DatosFiscales {
  cuit: string
  razonSocial: string
  activo: boolean
  certificado: CertificadoFiscal
}

export interface ListaFiscal {
  entorno: string
  cuits: CuitFiscal[]
}

export interface ResultadoProbar {
  vence: string
  entorno: string
}

export interface ClienteFiscal {
  listar(): Promise<ListaFiscal>
  guardarDatos(cuit: string, datos: DatosFiscales, pin: string): Promise<void>
  cargarCertificado(cuit: string, certPem: string, clavePem: string, pin: string): Promise<void>
  probar(cuit: string): Promise<ResultadoProbar>
}

export function crearClienteFiscal(_api: Api): ClienteFiscal {
  const sinHacer = async (): Promise<never> => {
    throw new Error('no implementado')
  }
  return { listar: sinHacer, guardarDatos: sinHacer, cargarCertificado: sinHacer, probar: sinHacer }
}
