package taxrate

import "strings"

// Region-wide tax rules for the UK and Spain may cover several checkout subdivisions.
// Source: ISO 3166-2 parent codes, plus the historical English counties BRK and NTH.
var checkoutSubdivisionsByParentRegion = map[string]map[string]string{
	"GB": {
		"ENG": "BAS BBD BCP BDF BDG BEN BEX BIR BKM BNE BNH BNS BOL BPL BRC BRD BRK BRY BST BUR CAM CBF CHE CHW CLD CMA CMD CON COV CRY DAL DBY DER DEV DNC DOR DUD DUR EAL ENF ERY ESS ESX GAT GLS GRE HAL HAM HAV HCK HEF HIL HMF HNS HPL HRT HRW HRY IOS IOW ISL KEC KEN KHL KIR KTT KWL LAN LBH LCE LDS LEC LEW LIN LIV LND LUT MAN MDB MDW MIK MRT NBL NEL NET NFK NGM NLN NSM NTH NTT NTY NWM NYK OLD OXF PLY POR PTE RCC RCH RDB RDG RIC ROT RUT SAW SFK SFT SGC SHF SHN SHR SKP SLF SLG SND SOL SOM SOS SRY STE STH STN STS STT STY SWD SWK TAM TFW THR TOB TRF TWH WAR WBK WFT WGN WIL WKF WLL WLV WND WNM WOK WOR WRL WRT WSM WSX YOR",
		"NIR": "ABC AND ANN BFS CCG DRS FMO LBC MEA MUL NMD",
		"SCT": "ABD ABE AGB ANS CLK DGY DND EAY EDH EDU ELN ELS ERW FAL FIF GLG HLD IVC MLN MRY NAY NLK ORK PKN RFW SAY SCB SLK STG WDU WLN ZET",
		"WLS": "AGY BGE BGW CAY CGN CMN CRF CWY DEN FLN GWN MON MTY NTL NWP PEM POW RCT SWA TOF VGL WRX",
	},
	"ES": {
		"AN": "AL CA CO GR H J MA SE",
		"AR": "HU TE Z",
		"AS": "O",
		"CB": "S",
		"CL": "AV BU LE P SA SG SO VA ZA",
		"CM": "AB CR CU GU TO",
		"CN": "GC TF",
		"CT": "B GI L T",
		"EX": "BA CC",
		"GA": "C LU OR PO",
		"IB": "PM",
		"MC": "MU",
		"MD": "M",
		"NC": "NA",
		"PV": "BI SS VI",
		"RI": "LO",
		"VC": "A CS V",
	},
}

func CheckoutSubdivisionsCoveredByTaxRegion(country, region string) []string {
	return append([]string{region}, strings.Fields(checkoutSubdivisionsByParentRegion[country][region])...)
}

// ParentTaxRegionForCheckoutSubdivision returns the broader postal region when the address uses a county or province.
func ParentTaxRegionForCheckoutSubdivision(country, subdivision string) string {
	if subdivision == "" {
		return ""
	}
	for parent, children := range checkoutSubdivisionsByParentRegion[country] {
		for _, child := range strings.Fields(children) {
			if child == subdivision {
				return parent
			}
		}
	}
	return ""
}
