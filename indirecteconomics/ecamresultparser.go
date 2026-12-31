package indirecteconomics

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
)

type EcamResult struct {
	ProductionImpacts []EcamSectorResultOutput
	EmploymentImpacts []EcamSectorResultOutput
}

type EcamSectorResultOutput struct {
	Sector        string
	Benchmark     float64 // millions USD for production; jobs for employment
	PostShock     float64
	PercentChange *float64 // reported for production; absent for employment
	Change        *float64 // reported for employment; absent for production
}

func (er EcamResult) String() string {
	report := "Production\n"
	report += "Sector, Previous Output (millions USD), Post Shock Output (millions USD), Output Change (%)\n"
	for _, r := range er.ProductionImpacts {
		report += fmt.Sprintf("%s, %f, %f, %s\n", r.Sector, r.Benchmark, r.PostShock, ecamReportedValue(r.PercentChange))
	}
	report += "\n"
	report += "Labor\n"
	report += "Sector, Previous Employment, Post Shock Employment, Employment Change\n"
	for _, r := range er.EmploymentImpacts {
		report += fmt.Sprintf("%s, %f, %f, %s\n", r.Sector, r.Benchmark, r.PostShock, ecamReportedValue(r.Change))
	}
	return report
}

func ecamReportedValue(value *float64) string {
	if value == nil {
		return "not reported"
	}
	return strconv.FormatFloat(*value, 'f', 6, 64)
}

func ParseEcamResult(webResponse *http.Response) (EcamResult, error) {
	if webResponse == nil || webResponse.Body == nil {
		return EcamResult{}, errors.New("ECAM response has no body")
	}
	if webResponse.StatusCode != http.StatusOK {
		return EcamResult{}, fmt.Errorf("ECAM returned HTTP %d", webResponse.StatusCode)
	}
	scanner := bufio.NewScanner(webResponse.Body)
	for scanner.Scan() {
		fields := strings.SplitN(strings.TrimSpace(scanner.Text()), "|", 2)
		if len(fields) != 2 || fields[0] != "Exit_Code" {
			continue
		}
		code, err := strconv.Atoi(strings.TrimSpace(fields[1]))
		if err != nil {
			return EcamResult{}, fmt.Errorf("invalid ECAM exit code %q", fields[1])
		}
		if code != 0 {
			// Preserve the error contract used by callers to skip nonzero exits.
			return EcamResult{}, fmt.Errorf("ECAM server returned Error Code %d", code)
		}
		production, err := readEcamSection(scanner, "BEGIN_OUTPUT_LF", "END_OUTPUT_LF", ecamProduction)
		if err != nil {
			return EcamResult{}, err
		}
		employment, err := readEcamSection(scanner, "BEGIN_EMPLOYMENT_LF", "END_EMPLOYMENT_LF", ecamEmployment)
		if err != nil {
			return EcamResult{}, err
		}
		return EcamResult{ProductionImpacts: production, EmploymentImpacts: employment}, nil
	}
	if err := scanner.Err(); err != nil {
		return EcamResult{}, fmt.Errorf("read ECAM response: %w", err)
	}
	return EcamResult{}, errors.New("ECAM response has no Exit_Code")
}

type ecamSection string

const (
	ecamProduction ecamSection = "production"
	ecamEmployment ecamSection = "employment"
)

func nextEcamLine(scanner *bufio.Scanner) (string, error) {
	for scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); line != "" {
			return line, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read ECAM report: %w", err)
	}
	return "", errors.New("unexpected end of ECAM report")
}

func isEcamProductionHeader(line string) bool {
	fields := strings.Split(line, "|")
	if len(fields) != 4 {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(fields[0]), "TOTAL") &&
		strings.EqualFold(strings.TrimSpace(fields[1]), "output") &&
		strings.EqualFold(strings.TrimSpace(fields[2]), "quantity") &&
		strings.HasPrefix(strings.ToLower(strings.TrimSpace(fields[3])), "(orig")
}

func readEcamSection(scanner *bufio.Scanner, begin, end string, section ecamSection) ([]EcamSectorResultOutput, error) {
	line, err := nextEcamLine(scanner)
	if err != nil {
		return nil, fmt.Errorf("expected %s: %w", begin, err)
	}
	if line != begin {
		return nil, fmt.Errorf("expected %s, got %q", begin, line)
	}
	rows := make([]EcamSectorResultOutput, 0)
	headerSeen := false
	for {
		line, err := nextEcamLine(scanner)
		if err != nil {
			return nil, fmt.Errorf("expected %s: %w", end, err)
		}
		if line == end {
			if len(rows) == 0 {
				return nil, fmt.Errorf("ECAM %s section contains no results", section)
			}
			return rows, nil
		}
		if section == ecamProduction && isEcamProductionHeader(line) {
			if headerSeen || len(rows) != 0 {
				return nil, errors.New("unexpected ECAM production column header")
			}
			headerSeen = true
			continue
		}
		row, err := parseEcamSectorResult(line, section)
		if err != nil {
			return nil, fmt.Errorf("ECAM %s: %w", section, err)
		}
		rows = append(rows, row)
	}
}

// FIA production rows contain benchmark, post-shock output, percent change.
// Employment rows contain benchmark, post-shock employment, absolute change.
// Missing quantities remain nil; this parser never calculates economic values.
func parseEcamSectorResult(outputstring string, section ecamSection) (EcamSectorResultOutput, error) {
	fields := strings.Split(outputstring, "|")
	if len(fields) != 4 {
		return EcamSectorResultOutput{}, fmt.Errorf("expected 4 fields in sector row %q", outputstring)
	}
	for index := range fields {
		fields[index] = strings.TrimSpace(fields[index])
	}
	sector, err := abreviationToDetailedString(fields[0])
	if err != nil {
		return EcamSectorResultOutput{}, err
	}
	values := [3]float64{}
	for index := range values {
		value, err := strconv.ParseFloat(fields[index+1], 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return EcamSectorResultOutput{}, fmt.Errorf("invalid numeric field %q in sector row %q", fields[index+1], outputstring)
		}
		values[index] = value
	}
	result := EcamSectorResultOutput{Sector: sector, Benchmark: values[0], PostShock: values[1]}
	switch section {
	case ecamProduction:
		result.PercentChange = &values[2]
	case ecamEmployment:
		result.Change = &values[2]
	default:
		return EcamSectorResultOutput{}, fmt.Errorf("unknown ECAM section %q", section)
	}
	return result, nil
}

func abreviationToDetailedString(abrv string) (string, error) {
	switch strings.ToUpper(abrv) {
	case "AGR":
		return "Agriculture", nil
	case "LVS":
		return "Livestock and ranching", nil
	case "FRS":
		return "Forestry", nil
	case "FSH":
		return "Fishing", nil
	case "CRU":
		return "Oil gas and coal Extraction", nil
	case "MIN":
		return "Minerals mining", nil
	case "PWR":
		return "Electric power generation and supply", nil
	case "GAS":
		return "Natural gas distribution", nil
	case "WTR":
		return "Water sewage and other systems", nil
	case "CON":
		return "Construction", nil
	case "FOD":
		return "Food processing", nil
	case "BEV":
		return "Beverages", nil
	case "TBC":
		return "Tobacco", nil
	case "TEX":
		return "Textiles and wearing apparel", nil
	case "WOD":
		return "Wood manufacturing", nil
	case "PPP":
		return "Paper printing and publishing", nil
	case "CHM":
		return "Chemical processing and refining", nil
	case "MAN":
		return "General manufacturing", nil
	case "ELE":
		return "Electronic instruments", nil
	case "CAR":
		return "Transportation equipment manufacturing", nil
	case "FRN":
		return "Furniture manufacturing", nil
	case "COM":
		return "Post and communications", nil
	case "TRN":
		return "Transportation services", nil
	case "TRD":
		return "Wholesale and retail distribution", nil
	case "INF":
		return "Information processing and publication", nil
	case "FIN":
		return "Financial services and insurance", nil
	case "REC":
		return "Recreation activities", nil
	case "SER":
		return "All other services", nil
	case "ORG":
		return "Non-government associations", nil
	case "GOV":
		return "State and federal government", nil
	case "RWJ":
		return "Rest of world adjustment", nil
	case "IVJ":
		return "Inventory valuation adjustment", nil
	case "DWE":
		return "Owner occupied dwellings", nil
	case "TOTAL":
		return "Total", nil
	default:
		return abrv, errors.New("Could not parse " + abrv)
	}
}
