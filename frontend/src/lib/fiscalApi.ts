// Cliente HTTP de los datos fiscales y certificados por CUIT (RF-09, RN-21).
import type { Api } from './api'

export type EstadoCertificado = 'SIN_CERTIFICADO' | 'VIGENTE' | 'POR_VENCER' | 'VENCIDO'

export interface CertificadoFiscal {
  estado: EstadoCertificado
  vence: string | null
  diasRestantes: number
  huella: string
  /** Cuándo se cargó (T-NUE-74). */
  cargadoEn?: string | null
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
  /** Última vez que ARCA entregó un ticket con este certificado. */
  probadoEn?: string | null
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
  /** Rubros que el CUIT puede facturar (RF-54). Vacío = todos (T-PC3-05). */
  leerRubros(cuit: string): Promise<number[]>
  guardarRubros(cuit: string, rubroIds: number[], pin: string): Promise<number[]>
}

interface FilaJson {
  cuit: string
  razon_social: string
  activo: boolean
  domicilio: string
  inicio_actividades: string
  iibb: string
  punto_venta: number | null
  categoria: string
  certificado: { estado: EstadoCertificado; vence: string | null; dias_restantes: number; huella: string; cargado_en?: string | null }
  probado_en?: string | null
}

function aFila(f: FilaJson): CuitFiscal {
  return {
    cuit: f.cuit,
    razonSocial: f.razon_social,
    activo: f.activo,
    domicilio: f.domicilio,
    inicioActividades: f.inicio_actividades,
    iibb: f.iibb,
    puntoVenta: f.punto_venta,
    categoria: f.categoria,
    certificado: {
      estado: f.certificado.estado,
      vence: f.certificado.vence,
      diasRestantes: f.certificado.dias_restantes,
      huella: f.certificado.huella,
      ...(f.certificado.cargado_en !== undefined ? { cargadoEn: f.certificado.cargado_en } : {}),
    },
    ...(f.probado_en !== undefined ? { probadoEn: f.probado_en } : {}),
  }
}

export function crearClienteFiscal(api: Api): ClienteFiscal {
  const base = (cuit: string): string => `/api/fiscal/cuits/${encodeURIComponent(cuit)}`
  return {
    async listar() {
      const r = await api.pedir<{ entorno: string; cuits: FilaJson[] }>('GET', '/api/fiscal/cuits')
      return { entorno: r.entorno, cuits: r.cuits.map(aFila) }
    },
    async guardarDatos(cuit, d, pin) {
      await api.pedir('PUT', base(cuit), {
        domicilio: d.domicilio,
        inicio_actividades: d.inicioActividades,
        iibb: d.iibb,
        punto_venta: d.puntoVenta,
        categoria: d.categoria,
        pin,
      })
    },
    async cargarCertificado(cuit, certPem, clavePem, pin) {
      await api.pedir('POST', `${base(cuit)}/certificado`, { cert_pem: certPem, clave_pem: clavePem, pin })
    },
    async probar(cuit) {
      const r = await api.pedir<ResultadoProbar>('POST', `${base(cuit)}/wsaa/probar`, {})
      return { vence: r.vence, entorno: r.entorno }
    },
    async leerRubros(cuit) {
      const r = await api.pedir<{ rubro_ids: number[] | null }>('GET', `${base(cuit)}/rubros`)
      return r.rubro_ids ?? []
    },
    async guardarRubros(cuit, rubroIds, pin) {
      const r = await api.pedir<{ rubro_ids: number[] | null }>('PUT', `${base(cuit)}/rubros`, { rubro_ids: rubroIds, pin })
      return r.rubro_ids ?? []
    },
  }
}
