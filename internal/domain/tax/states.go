package tax

// stateNames are India's states and union territories by their GST state
// code, the two digits a GSTIN begins with, as GST's place of supply names
// them: "29-Karnataka" (Phase 20 Task 40b, ADR-681). 25 and 28 are kept for
// the codes issued before Daman and Diu joined Dadra and Nagar Haveli (26)
// and before Telangana (36) parted from Andhra Pradesh (37).
var stateNames = map[string]string{
	"01": "Jammu and Kashmir", "02": "Himachal Pradesh", "03": "Punjab", "04": "Chandigarh", "05": "Uttarakhand",
	"06": "Haryana", "07": "Delhi", "08": "Rajasthan", "09": "Uttar Pradesh", "10": "Bihar",
	"11": "Sikkim", "12": "Arunachal Pradesh", "13": "Nagaland", "14": "Manipur", "15": "Mizoram",
	"16": "Tripura", "17": "Meghalaya", "18": "Assam", "19": "West Bengal", "20": "Jharkhand",
	"21": "Odisha", "22": "Chhattisgarh", "23": "Madhya Pradesh", "24": "Gujarat", "25": "Daman and Diu",
	"26": "Dadra and Nagar Haveli and Daman and Diu", "27": "Maharashtra", "28": "Andhra Pradesh (before division)",
	"29": "Karnataka", "30": "Goa", "31": "Lakshadweep", "32": "Kerala", "33": "Tamil Nadu", "34": "Puducherry",
	"35": "Andaman and Nicobar Islands", "36": "Telangana", "37": "Andhra Pradesh", "38": "Ladakh", "97": "Other Territory",
}

// PlaceOfSupply is a GST state code as the return writes a place of supply,
// "29-Karnataka"; a code not listed is the code alone, never a wrong name.
func PlaceOfSupply(code string) string {
	if name, ok := stateNames[code]; ok {
		return code + "-" + name
	}
	return code
}
