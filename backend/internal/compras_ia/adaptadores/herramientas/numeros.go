package herramientas

import "regexp"

// numerosLargosRe son 7 dígitos o más, juntos o separados con espacios, puntos, guiones, barras o paréntesis: un
// teléfono, un documento o un CUIT (RN-24). Con menos quedan los nombres normales («Distribuidora 2000»).
var numerosLargosRe = regexp.MustCompile(`(?:[+(][\s\p{Zs}]?)*\p{Nd}(?:[\s\p{Zs}\p{Pd}./()_]{0,3}\p{Nd}){6,}`)

// sinNumerosLargos es por donde pasa todo nombre de proveedor o de cuenta antes de ir al modelo.
func sinNumerosLargos(s string) string { return numerosLargosRe.ReplaceAllString(s, "…") }
