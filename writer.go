package vdv452writer

import (
	"github.com/patrickbr/x10writer"
	"github.com/patrickbr/vdv452parser"
	"github.com/patrickbr/vdv452parser/vdv452"
	"strconv"
	"sort"
	"fmt"
)

type Writer struct {
	Outpath string
	x10 x10writer.X10Writer
}

func NewWriter(output string) *Writer {
	return &Writer{output, x10writer.X10Writer{}}
}

func (w *Writer) Write(vdv452 *vdv452parser.VDV452) error {
	w.writeValidity(vdv452, w.Outpath + "/basis_ver_gueltigkeit.x10")
	w.writeBaseVersions(vdv452, w.Outpath + "/menge_basis_versionen.x10")

	w.writePeriod(vdv452, w.Outpath + "/firmenkalender.x10")
	w.writeDayTypes(vdv452, w.Outpath + "/menge_tagesart.x10")

	w.writeLocationTypes(vdv452, w.Outpath + "/menge_onr_typ.x10")
	w.writeOrtTypes(vdv452, w.Outpath + "/menge_ort_typ.x10")

	w.writeVehicleTypes(vdv452, w.Outpath + "/menge_fzg_typ.x10")
	w.writeVehicles(vdv452, w.Outpath + "/fahrzeug.x10")

	w.writeShapes(vdv452, w.Outpath + "/rec_sel_zp.x10")

	w.writeStops(vdv452, w.Outpath + "/rec_ort.x10")
	w.writeOpDeps(vdv452, w.Outpath + "/menge_bereich.x10")

	w.writeLines(vdv452, w.Outpath + "/rec_lid.x10")
	w.writeRouteSequences(vdv452, w.Outpath + "/lid_verlauf.x10")
	w.writeJourneys(vdv452, w.Outpath + "/rec_frt.x10")
	w.writeJourneyTypes(vdv452, w.Outpath + "/menge_fahrtart.x10")

	w.writeTimeGroups(vdv452, w.Outpath + "/menge_fgr.x10")
	w.writeTravelTimes(vdv452, w.Outpath + "/sel_fzt_feld.x10")
	w.writeWaitTimes(vdv452, w.Outpath + "/ort_hztf.x10")

	w.writeNetwork(vdv452, w.Outpath + "/rec_sel.x10")
	w.writeDestinations(vdv452, w.Outpath + "/rec_znr.x10")
	w.writeAnouncements(vdv452, w.Outpath + "/rec_anr.x10")

	w.writeCompanies(vdv452, w.Outpath + "/zul_verkehrsbetrieb.x10")

	w.writeOrtsmarken(vdv452, w.Outpath + "/rec_om.x10")
	w.writeHaltepunkte(vdv452, w.Outpath + "/rec_hp.x10")

	w.writeUeberlaeufer(vdv452, w.Outpath + "/rec_ueb.x10")
	w.writeUeberlaeuferFahrzeit(vdv452, w.Outpath + "/ueb_fzt.x10")

	w.writeFahrtHaltezeit(vdv452, w.Outpath + "/rec_frt_hzt.x10")

	w.writeBlocks(vdv452, w.Outpath + "/rec_umlauf.x10")

	return nil
}

func (w *Writer) writeBlocks(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "REC_UMLAUF", []string{"BASIS_VERSION", "TAGESART_NR", "UM_UID", "ANF_ORT", "ANF_ONR_TYP", "END_ORT", "END_ONR_TYP", "FZG_TYP_NR"}, []string{"num", "num", "num", "num", "num", "num", "num", "num"}, []int{9, 3, 8, 6, 2, 6, 2, 3})

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeFahrtHaltezeit(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "REC_FRT_HZT", []string{"BASIS_VERSION", "FRT_FID", "ONR_TYP_NR", "ORT_NR", "FRT_HZT_ZEIT"}, []string{"num", "num", "num", "num", "num"}, []int{9, 10, 2, 6, 6})

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeUeberlaeuferFahrzeit(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "UEB_FZT", []string{"BASIS_VERSION", "BEREICH_NR", "FGR_NR", "ONR_TYP_NR", "ORT_NR", "UEB_ZIEL_TYP", "UEB_ZIEL", "UEB_FAHRZEIT"}, []string{"num", "num", "num", "num", "num", "num", "num", "num"}, []int{9, 3, 9, 2, 6, 2, 6, 6})

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeUeberlaeufer(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "REC_UEB", []string{"BASIS_VERSION", "BEREICH_NR", "ONR_TYP_NR", "ORT_NR", "UEB_ZIEL_TYP", "UEB_ZIEL", "UEB_LAENGE"}, []string{"num", "num", "num", "num", "num", "num", "num"}, []int{9, 3, 2, 6, 2, 6, 6})

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeHaltepunkte(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "REC_HP", []string{"BASIS_VERSION", "ONR_TYP_NR", "ORT_NR", "HALTEPUNKT_NR", "ZUSATZ_INFO"}, []string{"num", "num", "num", "num", "char"}, []int{9, 2, 6, 2, 40})

	for _, s := range vdv452.Stops {
		if s.Stop_Point_No == 0 {
			continue
		}
		w.x10.Row()
		w.x10.Int(vdv452.BaseVersion)

		w.x10.Int(int(s.Point_Type))
		w.x10.Int(int(s.Point_No))
		w.x10.Int(int(s.Stop_Point_No))
		w.x10.String(s.Point_Desc)
	}

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeOrtsmarken(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "REC_OM", []string{"BASIS_VERSION", "ONR_TYP_NR", "ORT_NR", "ORM_KUERZEL", "ORMACODE", "ORM_TEXT"}, []string{"num", "num", "num", "char", "num", "char"}, []int{9, 2, 6, 6, 5, 40})

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeCompanies(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "ZUL_VERKEHRSBETRIEB", []string{"BASIS_VERSION", "UNTERNEHMEN", "ABK_UNTERNEHMEN", "BETRIEBSGEBIET_BEZ"}, []string{"num", "num", "char", "char"}, []int{9, 3, 6, 40})

	for _, u := range vdv452.Companies {
		w.x10.Row()
		w.x10.Int(vdv452.BaseVersion)
		w.x10.Int(int(u.CompanyNo))
		w.x10.String(u.CompanyAbbr)
		w.x10.String(u.BusinessAreaDesc)
	}

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeAnouncements(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "REC_ANR", []string{"BASIS_VERSION", "ANR_NR", "ANR_TEXT"}, []string{"num", "num", "char"}, []int{9, 4, 200})

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeDestinations(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "REC_ZNR", []string{"BASIS_VERSION", "ZNR_NR", "FAHRERKURZTEXT", "SEITENTEXT", "ZNR_TEXT", "ZNR_CODE"}, []string{"num", "num", "char", "char", "char", "char"}, []int{9, 4, 44, 160, 160, 68})

	for _, d := range vdv452.Destinations {
		w.x10.Row()
		w.x10.Int(vdv452.BaseVersion)
		w.x10.Int(int(d.DestNo))
		w.x10.String(d.DestBriefText)
		w.x10.String(d.DestSideText)
		w.x10.String(d.DestFrontText)
		w.x10.String(d.Code)
	}

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeNetwork(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "REC_SEL", []string{"BASIS_VERSION", "BEREICH_NR", "ONR_TYP_NR", "ORT_NR", "SEL_ZIEL", "SEL_ZIEL_TYP", "SEL_LAENGE"}, []string{"num", "num", "num", "num", "num", "num", "num"}, []int{9, 3, 2, 6, 6, 2, 5})

	for opDep, edges := range vdv452.Network {

		for ft, meter := range edges {
			fromType := ft / 100000000000000
			fromPointNo := (ft - fromType * 100000000000000) / 100000000

			toType := (ft - fromType * 100000000000000 - fromPointNo * 100000000) / 1000000
			toPointNo := (ft - fromType * 100000000000000 - fromPointNo * 100000000 - toType * 1000000)

			w.x10.Row()
			w.x10.Int(vdv452.BaseVersion)
			w.x10.Int(int(opDep))
			w.x10.Int(int(fromType))
			w.x10.Int(int(fromPointNo))
			w.x10.Int(int(toPointNo))
			w.x10.Int(int(toType))
			w.x10.Int(int(meter))
		}
	}

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeJourneyTypes(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "MENGE_FAHRTART", []string{"BASIS_VERSION", "FAHRTART_NR", "STR_FAHRTART"}, []string{"num", "num", "char"}, []int{9, 2, 6})

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(1)
	w.x10.String("Norm")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(2)
	w.x10.String("B-In")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(3)
	w.x10.String("B-Aus")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(4)
	w.x10.String("Zuf")

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeTimeGroups(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "MENGE_FGR", []string{"BASIS_VERSION", "FGR_NR", "FGR_TEXT"}, []string{"num", "num", "num"}, []int{9, 9, 40})

	for id, _ := range vdv452.WaitTimes {
		w.x10.Row()
		w.x10.Int(vdv452.BaseVersion)
		w.x10.Int(int(id))
		w.x10.String(strconv.Itoa(int(id)))
	}

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeShapes(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "REC_SEL_ZP", []string{"BASIS_VERSION", "BEREICH_NR", "ONR_TYP_NR", "ORT_NR", "SEL_ZIEL", "SEL_ZIEL_TYPE", "ZP_ONR", "ZP_TYP", "SEL_ZP_LAENGE", "ZP_LFD_NR"}, []string{"num", "num", "num", "num", "num", "num", "num", "num", "num", "num"}, []int{9, 3, 2, 6, 6, 2, 6, 2, 5, 3})

	// TODO

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeVehicles(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "FAHRZEUG", []string{"BASIS_VERSION", "FZG_NR", "FZG_TYP_NR", "POLKENN", "UNTERNEHMEN"}, []string{"num", "num", "num", "char", "num"}, []int{9, 4, 3, 20, 3})

	// TODO

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeVehicleTypes(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "MENGE_FZG_TYP", []string{"BASIS_VERSION", "FZG_TYP_NR", "FZG_LAENGE", "FZG_TYP_SITZ", "FZG_TYP_STEH", "FZG_TYP_TEXT", "SONDER_PLATZ", "STR_FZG_TYP"}, []string{"num", "num", "num", "num", "num", "char", "num", "char"}, []int{9, 3, 2, 3, 3, 40, 3, 6})

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(1)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.String("Straßenbahn/Tram")
	w.x10.Int(0)
	w.x10.String("Tram")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(2)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.String("U-Bahn")
	w.x10.Int(0)
	w.x10.String("U-Bahn")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(3)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.String("Zug")
	w.x10.Int(0)
	w.x10.String("Zug")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(4)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.String("Bus")
	w.x10.Int(0)
	w.x10.String("Bus")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(5)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.String("Fähre/Schiff")
	w.x10.Int(0)
	w.x10.String("Schiff")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(6)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.String("Kabelbahn")
	w.x10.Int(0)
	w.x10.String("Kabel")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(7)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.String("Seilbahn")
	w.x10.Int(0)
	w.x10.String("Seilb")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(8)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.String("Zahnradbahn")
	w.x10.Int(0)
	w.x10.String("ZRad")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(12)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.String("Oberleitungsbus")
	w.x10.Int(0)
	w.x10.String("OBus")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(13)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.Int(0)
	w.x10.String("Monorail")
	w.x10.Int(0)
	w.x10.String("Mono")

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeOrtTypes(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "MENGE_ORT_TYP", []string{"BASIS_VERSION", "ORT_TYP_NR", "ONR_TYP_TEXT"}, []string{"num", "num", "char"}, []int{9, 2, 40})

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(1)
	w.x10.String("Haltestelle")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(2)
	w.x10.String("Betriebshof")

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeLocationTypes(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "MENGE_ONR_TYP", []string{"BASIS_VERSION", "ONR_TYP_NR", "STR_ONR_TYP", "ONR_TYP_TEXT"}, []string{"num", "num", "char", "char"}, []int{9, 2, 6, 40})

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(1)
	w.x10.String("HP")
	w.x10.String("Haltepunkt")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(2)
	w.x10.String("BHOF")
	w.x10.String("Betriebshof")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(3)
	w.x10.String("OM")
	w.x10.String("Ortsmarkte")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(4)
	w.x10.String("LSA")
	w.x10.String("LSA-Punkt")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(5)
	w.x10.String("RZP")
	w.x10.String("Routenzwischenpunkt")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(6)
	w.x10.String("BP")
	w.x10.String("Betriebspunkt")

	w.x10.Row()
	w.x10.Int(vdv452.BaseVersion)
	w.x10.Int(7)
	w.x10.String("GP")
	w.x10.String("Grenzpunkt")

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeBaseVersions(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "MENGE_BASIS_VERSIONEN", []string{"BASIS_VERSION", "BASIS_VERSION_TEXT"}, []string{"num", "char"}, []int{9, 40})
	w.x10.Row()

	w.x10.Int(vdv452.BaseVersion)
	w.x10.String(vdv452.BaseVersionText)

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeValidity(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "BASIS_VER_GUELTIGKEIT", []string{"VER_GUELTIGKEIT", "BASIS_VERSION"}, []string{"num", "num"}, []int{8, 9})
	w.x10.Row()

	w.x10.Int(vdv452.Validity)
	w.x10.Int(vdv452.BaseVersion)

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeWaitTimes(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "ORT_HZTF", []string{"BASIS_VERSION", "FGR_NR", "ONR_TYP_NR", "ORT_NR", "HP_HZT"}, []string{"num", "num", "num", "num", "num"}, []int{9, 9, 2, 6, 6})

	for gruppe, times := range vdv452.WaitTimes {
		for ft, sec := range times {
			fromType := ft / 1000000
			fromPointNo := (ft - fromType * 1000000)

			w.x10.Row()
			w.x10.Int(vdv452.BaseVersion)
			w.x10.Int(int(gruppe))
			w.x10.Int(int(fromType))
			w.x10.Int(int(fromPointNo))
			w.x10.Int(int(sec))
		}
	}

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeTravelTimes(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "SEL_FZT_FELD", []string{"BASIS_VERSION", "BEREICH_NR", "FGR_NR", "ONR_TYP_NR", "ORT_NR", "SEL_ZIEL", "SEL_ZIEL_TYP", "SEL_FZT"}, []string{"num", "num", "num", "num", "num", "num", "num", "num"}, []int{9, 3, 9, 2, 6, 6, 2, 6})

	for id, times := range vdv452.TravelTimes {
		opDep := id / 1000000000
		gruppe := id - opDep * 1000000000

		for ft, sec := range times {
			fromType := ft / 100000000000000
			fromPointNo := (ft - fromType * 100000000000000) / 100000000

			toType := (ft - fromType * 100000000000000 - fromPointNo * 100000000) / 1000000
			toPointNo := (ft - fromType * 100000000000000 - fromPointNo * 100000000 - toType * 1000000)

			w.x10.Row()
			w.x10.Int(vdv452.BaseVersion)
			w.x10.Int(int(opDep))
			w.x10.Int(int(gruppe))
			w.x10.Int(int(fromType))
			w.x10.Int(int(fromPointNo))
			w.x10.Int(int(toPointNo))
			w.x10.Int(int(toType))
			w.x10.Int(int(sec))
		}
	}

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeJourneys(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "REC_FRT", []string{"BASIS_VERSION", "FRT_FID", "FRT_START", "LI_NR", "TAGESART_NR", "LI_KU_NR", "FAHRTART_NR", "FGR_NR", "STR_LI_VAR", "UM_UID", "ZUGNR"}, []string{"num", "num", "num", "num", "num", "num", "num", "char", "num", "num", "num"}, []int{9, 10, 6, 6, 3, 6, 2, 9, 6, 8, 7})

	for _, j := range vdv452.Journeys {
		w.x10.Row()
		w.x10.Int(vdv452.BaseVersion)

		w.x10.Int(int(j.JourneyNo))
		w.x10.Int(j.DepartureTime)
		w.x10.Int(j.LineNo)
		w.x10.Int(j.DayTypeNo)

		w.x10.Int(1)

		w.x10.Int(j.JourneyType)
		w.x10.Int(j.TimingGroupNo)
		w.x10.String(j.RouteAbbr)

		if j.BlockNo > 0 {
			w.x10.Int(j.BlockNo)
		} else {
			w.x10.Int(0)
		}
		w.x10.Int(j.TrainNo)
	}


	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeRouteSequences(feed *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "LID_VERLAUF", []string{"BASIS_VERSION", "LI_LFD_NR", "LI_NR", "STR_LI_VAR", "ONR_TYP_NR", "ORT_NR", "ZNR_NR", "ANR_NR", "EINFANGBEREICH", "LI_KNOTEN", "PRODUKTIV", "EINSTEIGEVERBOT", "AUSSTEIGEVERBOT", "INNERORTSVERBOT", "BEDARFSHALT"}, []string{"num", "num", "num", "char", "num", "num", "num", "num", "num", "num", "num", "num", "num", "num", "num"}, []int{9, 3, 6, 6, 2, 6, 4, 4, 3, 1, 1, 1, 1, 1, 1})

	sorted := make([]*vdv452.Line, 0)
	for _, d := range feed.Lines {
		sorted = append(sorted, d)
	}

	sort.Slice(sorted, func(i, j int) bool { return sorted[i].LineNo < sorted[j].LineNo || (sorted[i].LineNo == sorted[j].LineNo && sorted[i].RouteNo < sorted[j].RouteNo)})

	for _, d := range sorted {
		for _, rs := range d.Sequence {
			w.x10.Row()
			w.x10.Int(feed.BaseVersion)

			w.x10.Int(rs.SequenceNo)
			w.x10.Int(d.LineNo)
			w.x10.String(d.RouteAbbr)
			w.x10.Int(rs.PointType)
			w.x10.Int(rs.PointNo)
			w.x10.Int(rs.DestNo)
			w.x10.Int(0)
			w.x10.Int(0)
			w.x10.Bool(rs.LineNode)
			w.x10.Bool(rs.Productive)
			w.x10.Bool(rs.NoBoarding)
			w.x10.Bool(rs.NoAlighting)
			w.x10.Bool(false)
			w.x10.Bool(rs.RequestStop)
		}
	}


	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeLines(feed *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "REC_LID", []string{"BASIS_VERSION", "LI_NR", "STR_LI_VAR", "ROUTEN_NR", "LI_RI_NR", "BEREICH_NR", "LI_KUERZEL", "LIDNAME", "ROUTEN_ART", "LINIEN_CODE"}, []string{"num", "num", "char", "num", "num", "num", "char", "char", "num", "num"}, []int{9, 6, 6, 3, 3, 3, 6, 40, 2, 2})

	sorted := make([]*vdv452.Line, 0)
	for _, d := range feed.Lines {
		sorted = append(sorted, d)
	}

	sort.Slice(sorted, func(i, j int) bool { return sorted[i].LineNo < sorted[j].LineNo || (sorted[i].LineNo == sorted[j].LineNo && sorted[i].RouteNo < sorted[j].RouteNo)})

	for _, d := range sorted {
		w.x10.Row()
		w.x10.Int(feed.BaseVersion)

		if d.LineNo > 9999 {
			panic(fmt.Errorf("Max value of LI_NR is 9999, see VDV 452 standard (value was %d)", d.LineNo))
		}
		w.x10.Int(int(d.LineNo))

		w.x10.String(d.RouteAbbr)

		w.x10.Int(d.RouteNo) // TODO !!!!!

		w.x10.Int(int(d.Direction))

		w.x10.Int(int(d.OpDepNo))

		w.x10.String(d.LineAbbr)

		w.x10.String(d.LineDesc)

		w.x10.Int(int(d.RouteType))

		w.x10.Int(0)
	}


	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeOpDeps(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "MENGE_BEREICH", []string{"BASIS_VERSION", "BEREICH_NR", "STR_BEREICH", "BEREICH_TEXT",}, []string{"num", "num", "char", "char"}, []int{9, 3, 6, 40})

	for _, d := range vdv452.OperatingDepartments {
		w.x10.Row()
		w.x10.Int(vdv452.BaseVersion)

		w.x10.Int(int(d.OpDepNo))
		w.x10.String(d.OpDepAbbr)
		w.x10.String(d.OpDepDesc)
	}


	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeStops(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "REC_ORT", []string{"BASIS_VERSION", "ONR_TYP_NR", "ORT_NR", "ORT_NAME", "ORT_REF_ORT", "ORT_REF_ORT_TYP", "ORT_REF_ORT_LANGNR", "ORT_REF_ORT_KUERZEL", "ORT_REF_ORT_NAME", "ZONE_WABE_NR", "ORT_POS_LAENGE", "ORT_POS_BREITE", "HST_NR_LOKAL", "HST_NR_NATIONAL", "HST_NR_INTERNATIONAL"}, []string{"num", "num", "num", "char", "num", "num", "num", "char", "char", "num", "num", "num", "num", "num", "char"}, []int{9, 2, 6, 40, 6, 2, 7, 8, 40, 5, 10, 10, 9, 9, 30})

	for _, s := range vdv452.Stops {
		w.x10.Row()
		w.x10.Int(vdv452.BaseVersion)

		w.x10.Int(int(s.Point_Type))
		w.x10.Int(int(s.Point_No))
		w.x10.String(s.Point_Desc)

		if s.Stop_No > 0 {
			w.x10.Int(int(s.Stop_No))
			w.x10.Int(int(s.Stop_Type))
			w.x10.Int(0)
			w.x10.String(s.Stop_Abbr)
			w.x10.String(s.Stop_Desc)
		} else {
			w.x10.Int(0)
			w.x10.Int(0)
			w.x10.Int(0)
			w.x10.String("")
			w.x10.String("")
		}

		w.x10.Int(0)

		grad := int(s.Longitude)
		minraw := (s.Longitude - float32(grad)) * 60
		sec := (minraw - float32(int(minraw))) * 60.0
		w.x10.Int(grad * 10000000 + int(minraw) * 100000 + int(sec * 1000))

		grad = int(s.Latitude)
		minraw = (s.Latitude - float32(grad)) * 60
		sec = (minraw - float32(int(minraw))) * 60.0
		w.x10.Int(grad * 10000000 + int(minraw) * 100000 + int(sec * 1000))

		w.x10.Int(int(s.Point_No))
		w.x10.Int(0)

		w.x10.String(s.Stop_No_International)
	}

	w.x10.CloseTable()
	return nil
}

func (w *Writer) writePeriod(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "FIRMENKALENDER", []string{"BASIS_VERSION", "BETRIEBSTAG", "BETRIEBSTAG_TEXT", "TAGESART_NR"}, []string{"num", "num", "char", "num"}, []int{9, 8, 40, 3})

	type row struct {
		date int
		desc string
		typeNo int
	}

	sorted := make([]row, 0)
	for _, dt := range vdv452.DayTypes {
		for date, _ := range dt.OperatingDays {
			sorted = append(sorted, row{int(date), dt.DayTypeDesc, dt.DayTypeNo})
		}
	}

	sort.Slice(sorted, func(i, j int) bool { return sorted[i].date < sorted[j].date})

	for _, r := range sorted {
		w.x10.Row()
		w.x10.Int(vdv452.BaseVersion)

		w.x10.Int(r.date)

		w.x10.String(r.desc)

		w.x10.Int(r.typeNo)
	}


	w.x10.CloseTable()
	return nil
}

func (w *Writer) writeDayTypes(vdv452 *vdv452parser.VDV452, path string) error {
	w.x10.OpenTable(path, "MENGE_TAGESART", []string{"BASIS_VERSION", "TAGESART_NR", "TAGESART_TEXT",}, []string{"num", "num", "char"}, []int{9, 3, 40})

	for _, dt := range vdv452.DayTypes {
		w.x10.Row()
		w.x10.Int(vdv452.BaseVersion)

		w.x10.Int(int(dt.DayTypeNo))

		w.x10.String(dt.DayTypeDesc)
	}


	w.x10.CloseTable()
	return nil
}

