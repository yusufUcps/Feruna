package service

import (
	"fmt"
	"sort"
	"strings"

	"github.com/yusufUcps/Feruna/internal/model/web"
)

type evolveAttributeScore struct {
	Name  string
	Score int
}

func buildEvolveInfluenceSummary(items []web.GenerateEvolveRecipeOpenAIItem) string {
	if len(items) == 0 {
		return "Tidak ada item evolusi sehingga tidak ada pengaruh tambahan pada beast."
	}

	totalQuantity := 0
	attributeScores := make(map[string]int)
	typeScores := make(map[string]int)
	itemNotes := make([]string, 0, len(items))

	for _, item := range items {
		totalQuantity += item.Quantity

		itemType := normalizeInfluenceLabel(item.Type)
		if itemType != "" {
			typeScores[itemType] += item.Quantity + max(1, len(item.Effects))
		}

		attributeNames := make([]string, 0, len(item.Attributes))
		for _, attr := range item.Attributes {
			name := strings.TrimSpace(attr.Name)
			if name == "" {
				continue
			}
			attributeNames = append(attributeNames, name)
			attributeScores[strings.ToLower(name)] += item.Quantity + max(1, len(item.Effects))
		}

		if len(attributeNames) == 0 {
			attributeNames = append(attributeNames, "tanpa unsur dominan")
		}

		influence := describeItemInfluence(item, totalQuantity)
		typeNote := describeItemTypeInfluence(item)
		itemNotes = append(itemNotes, fmt.Sprintf("%s (%dx) bertipe %s, membawa nuansa %s, %s, dan %s.", item.Name, item.Quantity, fallbackText(itemType, "tidak terklasifikasi"), joinWithComma(attributeNames), typeNote, influence))
	}

	scoredAttributes := sortAttributeScores(attributeScores)
	scoredTypes := sortAttributeScores(typeScores)
	topAttributes := make([]string, 0, min(3, len(scoredAttributes)))
	for i := 0; i < len(scoredAttributes) && i < 3; i++ {
		topAttributes = append(topAttributes, scoredAttributes[i].Name)
	}

	topTypes := make([]string, 0, min(3, len(scoredTypes)))
	for i := 0; i < len(scoredTypes) && i < 3; i++ {
		topTypes = append(topTypes, scoredTypes[i].Name)
	}

	mutationState := describeMutationState(scoredAttributes)
	compositionNote := describeCompositionOutcome(scoredAttributes)
	conflictNote := describeAttributeConflict(scoredAttributes)
	minorTraceNote := describeMinorTrace(items, totalQuantity)
	structureNote := describeTypeCompositionOutcome(scoredTypes)
	equipmentNote := describeEquipmentOutcome(items, totalQuantity)
	speciesNote := describeSpeciesMutationOutcome(items, totalQuantity)
	skillNote := describeSkillMutationOutcome(items, totalQuantity)

	parts := []string{
		fmt.Sprintf("Analisis evolusi item: %s", strings.Join(itemNotes, " ")),
		fmt.Sprintf("Dominasi komposisi saat ini mengarah pada unsur %s.", fallbackText(joinWithComma(topAttributes), "campuran liar tanpa unsur utama yang jelas")),
		fmt.Sprintf("Dominasi fungsi item mengarah pada pola %s.", fallbackText(joinWithComma(topTypes), "mutasi umum tanpa pola fungsi yang jelas")),
		fmt.Sprintf("Status perubahan tubuh beast: %s", mutationState),
		fmt.Sprintf("Dampak komposisi item pada bentuk akhir: %s", compositionNote),
		fmt.Sprintf("Arah perubahan struktur tubuh dan gaya bertarung: %s", structureNote),
	}

	if conflictNote != "" {
		parts = append(parts, conflictNote)
	}
	if speciesNote != "" {
		parts = append(parts, speciesNote)
	}
	if equipmentNote != "" {
		parts = append(parts, equipmentNote)
	}
	if skillNote != "" {
		parts = append(parts, skillNote)
	}
	if minorTraceNote != "" {
		parts = append(parts, minorTraceNote)
	}

	parts = append(parts, "Semua item harus terasa di hasil akhir beast. Item dominan wajib mengubah tubuh, aura, atribut, spesies, perlengkapan, skill, atau gaya bertarung secara jelas. Item minor tetap meninggalkan jejak kecil, kecuali benar-benar kalah komposisi dan harus dijelaskan sebagai pengaruh yang terlalu lemah untuk memicu mutasi penuh. Jika item berupa senjata, armor, alat, relik, atau komponen mekanik, hasil akhir beast harus secara eksplisit dijelaskan apakah benda itu menyatu ke tubuh, mengubah organ atau bentuk tubuh menjadi menyerupai alat, dipakai sebagai gear permanen, atau hanya dibawa sebagai perlengkapan biasa. Skill beast juga boleh bermutasi, berganti tipe, bergabung, atau diwarisi dari item jika deskripsi item, efek item, atau skill bawaan item mendukungnya.")

	return strings.Join(parts, " ")
}

func describeItemInfluence(item web.GenerateEvolveRecipeOpenAIItem, totalQuantity int) string {
	if totalQuantity <= 0 {
		totalQuantity = item.Quantity
	}

	share := float64(item.Quantity) / float64(totalQuantity)
	switch {
	case share >= 0.45:
		return "menjadi pengaruh dominan yang sangat kuat"
	case share >= 0.25:
		return "memberikan pengaruh besar pada mutasi"
	case share >= 0.12:
		return "memberikan pengaruh menengah yang masih terasa"
	default:
		return "hanya menyisakan jejak tipis karena jumlahnya sedikit"
	}
}

func sortAttributeScores(scores map[string]int) []evolveAttributeScore {
	result := make([]evolveAttributeScore, 0, len(scores))
	for name, score := range scores {
		if strings.TrimSpace(name) == "" {
			continue
		}
		result = append(result, evolveAttributeScore{
			Name:  name,
			Score: score,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Score == result[j].Score {
			return result[i].Name < result[j].Name
		}
		return result[i].Score > result[j].Score
	})

	return result
}

func describeMutationState(scored []evolveAttributeScore) string {
	if len(scored) == 0 {
		return "tidak ada mutasi besar; beast lebih banyak mengalami penguatan ringan tanpa unsur baru yang kuat."
	}

	if len(scored) == 1 {
		return fmt.Sprintf("terjadi mutasi terarah dengan fokus kuat pada unsur %s.", scored[0].Name)
	}

	if len(scored) >= 3 && isMultiAspectBlend(scored[:min(4, len(scored))]) {
		return fmt.Sprintf("terjadi mutasi multi-aspek; unsur %s membentuk evolusi berlapis yang sama-sama terasa pada tubuh, aura, dan gaya bertarung.", joinTopNames(scored, 4))
	}

	top := scored[0]
	second := scored[1]

	switch {
	case top.Score >= second.Score*2:
		return fmt.Sprintf("terjadi mutasi dominan; unsur %s menelan pengaruh lain dan membentuk evolusi yang fokus.", top.Name)
	case abs(top.Score-second.Score) <= 1:
		return fmt.Sprintf("terjadi mutasi hibrida; unsur %s dan %s sama-sama kuat dan saling berebut bentuk akhir.", top.Name, second.Name)
	default:
		return fmt.Sprintf("terjadi mutasi campuran; unsur %s paling kuat tetapi masih jelas dipengaruhi unsur %s.", top.Name, second.Name)
	}
}

func describeCompositionOutcome(scored []evolveAttributeScore) string {
	if len(scored) == 0 {
		return "komposisi item terlalu netral sehingga perubahan utama lebih berupa peningkatan kualitas daripada perubahan spesies."
	}

	if len(scored) == 1 {
		return fmt.Sprintf("komposisi sangat stabil dan mendorong evolusi tunggal bertema %s.", scored[0].Name)
	}

	if len(scored) >= 3 && isMultiAspectBlend(scored[:min(4, len(scored))]) {
		return fmt.Sprintf("komposisi kaya dan berlapis sehingga hasil evolusi sebaiknya memadukan %s sekaligus, bukan hanya memilih dua unsur utama.", joinTopNames(scored, 4))
	}

	top := scored[0]
	second := scored[1]
	if abs(top.Score-second.Score) <= 1 {
		return fmt.Sprintf("komposisi hampir seimbang sehingga hasil evolusi sebaiknya menjadi beast campuran dengan ciri %s dan %s yang sama-sama terlihat.", top.Name, second.Name)
	}

	return fmt.Sprintf("komposisi tidak seimbang; unsur %s menjadi kerangka utama, sedangkan %s hadir sebagai lapisan sekunder pada tubuh, aura, atau skill.", top.Name, second.Name)
}

func describeAttributeConflict(scored []evolveAttributeScore) string {
	if len(scored) < 2 {
		return ""
	}

	pairs := map[string]string{
		"api:es":         "Konflik api dan es terdeteksi; hasil akhir dapat berupa frostflame, uap beku, retakan termal, atau tubuh dua suhu yang tidak stabil.",
		"es:api":         "Konflik api dan es terdeteksi; hasil akhir dapat berupa frostflame, uap beku, retakan termal, atau tubuh dua suhu yang tidak stabil.",
		"petir:air":      "Sinergi petir dan air terdeteksi; hasil akhir dapat membawa plasma basah, organ konduktif, atau sambaran berantai dari tubuh cair.",
		"air:petir":      "Sinergi petir dan air terdeteksi; hasil akhir dapat membawa plasma basah, organ konduktif, atau sambaran berantai dari tubuh cair.",
		"cahaya:kegelapan": "Benturan cahaya dan kegelapan terdeteksi; hasil akhir bisa menjadi beast gerhana dengan aura ganda, mata terbelah, atau moralitas energi yang tidak stabil.",
		"kegelapan:cahaya": "Benturan cahaya dan kegelapan terdeteksi; hasil akhir bisa menjadi beast gerhana dengan aura ganda, mata terbelah, atau moralitas energi yang tidak stabil.",
		"racun:tumbuhan": "Interaksi racun dan tumbuhan terdeteksi; hasil akhir dapat menjadi flora predator, spora korosif, atau daging yang menumbuhkan duri beracun.",
		"tumbuhan:racun": "Interaksi racun dan tumbuhan terdeteksi; hasil akhir dapat menjadi flora predator, spora korosif, atau daging yang menumbuhkan duri beracun.",
	}

	for i := 0; i < len(scored) && i < 3; i++ {
		for j := i + 1; j < len(scored) && j < 3; j++ {
			key := fmt.Sprintf("%s:%s", scored[i].Name, scored[j].Name)
			if note, ok := pairs[key]; ok {
				return note
			}
		}
	}

	return ""
}

func describeMinorTrace(items []web.GenerateEvolveRecipeOpenAIItem, totalQuantity int) string {
	if totalQuantity <= 0 {
		return ""
	}

	traces := make([]string, 0)
	for _, item := range items {
		share := float64(item.Quantity) / float64(totalQuantity)
		if share > 0.12 {
			continue
		}
		traces = append(traces, item.Name)
	}

	if len(traces) == 0 {
		return ""
	}

	return fmt.Sprintf("Item %s berada pada komposisi kecil, jadi pengaruhnya tidak hilang total tetapi hanya muncul sebagai detail minor, organ tambahan, corak kecil, atau efek samping ringan.", joinWithComma(traces))
}

func normalizeInfluenceLabel(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func describeItemTypeInfluence(item web.GenerateEvolveRecipeOpenAIItem) string {
	itemType := normalizeInfluenceLabel(item.Type)

	switch {
	case containsAny(itemType, "weapon", "senjata", "blade", "sword", "gun", "cannon", "bow", "spear", "hammer"):
		return "berpotensi mengubah anggota tubuh menjadi senjata biologis, gear tempur, atau perlengkapan yang dibawa"
	case containsAny(itemType, "armor", "armour", "shield", "helmet", "plate", "perisai", "zirah"):
		return "berpotensi menebalkan tubuh menjadi lapisan armor, karapas, helm, atau perlindungan menyatu"
	case containsAny(itemType, "tool", "alat", "device", "engine", "machine", "mekanik", "gadget"):
		return "berpotensi menambah organ fungsional, modul mekanik, bentuk utilitas, atau mode kerja khusus"
	case containsAny(itemType, "core", "orb", "gem", "crystal", "relic", "artifact", "jantung", "inti"):
		return "berpotensi menanam inti energi baru yang mengatur mutasi, aura, dan kestabilan evolusi"
	case containsAny(itemType, "seed", "egg", "bone", "fang", "horn", "shell", "claw", "spore", "organ"):
		return "berpotensi menggeser spesies, anatomi, insting, atau organ beast secara langsung"
	default:
		return "tetap dapat memengaruhi wujud, spesies, fungsi tubuh, atau perlengkapan jika efek dan deskripsinya mendukung"
	}
}

func describeTypeCompositionOutcome(scored []evolveAttributeScore) string {
	if len(scored) == 0 {
		return "komposisi tipe item tidak cukup jelas sehingga perubahan bentuk lebih ditentukan oleh atribut dan efek spesifik item."
	}

	if len(scored) == 1 {
		return fmt.Sprintf("mutasi mengikuti pola %s secara kuat sehingga bentuk akhir sebaiknya konsisten dengan fungsi item tersebut.", scored[0].Name)
	}

	if len(scored) >= 3 && isMultiAspectBlend(scored[:min(4, len(scored))]) {
		return fmt.Sprintf("fungsi item membentuk kombinasi multi-peran %s, sehingga beast akhir dapat sekaligus berubah spesies, anatomi, dan perlengkapan.", joinTopNames(scored, 4))
	}

	top := scored[0]
	second := scored[1]
	if abs(top.Score-second.Score) <= 1 {
		return fmt.Sprintf("pola %s dan %s sama-sama kuat sehingga beast akhir sebaiknya memiliki fungsi ganda, misalnya spesies berubah sambil memakai atau menyatu dengan perlengkapan tertentu.", top.Name, second.Name)
	}

	return fmt.Sprintf("pola %s menjadi kerangka utama perubahan, sementara %s muncul sebagai lapisan sekunder pada anatomi, perlengkapan, atau siluet beast.", top.Name, second.Name)
}

func describeEquipmentOutcome(items []web.GenerateEvolveRecipeOpenAIItem, totalQuantity int) string {
	if totalQuantity <= 0 {
		return ""
	}

	equipmentItems := make([]string, 0)
	mergedItems := make([]string, 0)

	for _, item := range items {
		itemType := normalizeInfluenceLabel(item.Type)
		if !containsAny(itemType, "weapon", "senjata", "armor", "armour", "shield", "tool", "alat", "device", "engine", "machine", "helmet", "plate", "cannon", "gun", "blade", "sword", "bow", "spear", "hammer") {
			continue
		}

		equipmentItems = append(equipmentItems, item.Name)
		share := float64(item.Quantity) / float64(totalQuantity)
		if share >= 0.25 {
			mergedItems = append(mergedItems, item.Name)
		}
	}

	if len(equipmentItems) == 0 {
		return ""
	}

	if len(mergedItems) > 0 {
		return fmt.Sprintf("Item perlengkapan seperti %s cukup dominan, jadi evolusi akhir sebaiknya menjelaskan dengan tegas apakah perlengkapan itu menyatu ke tubuh, membentuk anggota tubuh baru, menjadi armor permanen, atau dipakai sebagai senjata bawaan.", joinWithComma(mergedItems))
	}

	return fmt.Sprintf("Item perlengkapan seperti %s hadir dalam jumlah kecil, jadi wujud akhirnya boleh hanya membawa gear tersebut atau memiliki adaptasi ringan tanpa fusi total.", joinWithComma(equipmentItems))
}

func describeSpeciesMutationOutcome(items []web.GenerateEvolveRecipeOpenAIItem, totalQuantity int) string {
	if totalQuantity <= 0 {
		return ""
	}

	biologicalItems := make([]string, 0)
	for _, item := range items {
		itemType := normalizeInfluenceLabel(item.Type)
		if containsAny(itemType, "seed", "egg", "bone", "fang", "horn", "shell", "claw", "spore", "organ", "core", "relic", "artifact") {
			biologicalItems = append(biologicalItems, item.Name)
			continue
		}

		description := normalizeInfluenceLabel(item.Description)
		if containsAny(description, "species", "spesies", "mutasi", "evolve", "evolusi", "tanduk", "cangkang", "duri", "sayap", "ekor", "organ", "kerangka") {
			biologicalItems = append(biologicalItems, item.Name)
		}
	}

	if len(biologicalItems) == 0 {
		return ""
	}

	return fmt.Sprintf("Item %s punya potensi biologis tinggi, jadi hasil akhir boleh mengubah spesies, silsilah, organ, kerangka, bulu, sisik, tanduk, sayap, atau bentuk tubuh beast selama tetap terasa sebagai evolusi dari beast asal.", joinWithComma(biologicalItems))
}

func describeSkillMutationOutcome(items []web.GenerateEvolveRecipeOpenAIItem, totalQuantity int) string {
	if totalQuantity <= 0 {
		return ""
	}

	skillDrivenItems := make([]string, 0)
	majorSkillItems := make([]string, 0)

	for _, item := range items {
		if !itemCanMutateSkills(item) {
			continue
		}

		skillDrivenItems = append(skillDrivenItems, item.Name)

		share := float64(item.Quantity) / float64(totalQuantity)
		if share >= 0.18 || len(item.Effects) >= 2 {
			majorSkillItems = append(majorSkillItems, item.Name)
		}
	}

	if len(skillDrivenItems) == 0 {
		return "Skill beast tetap boleh menyesuaikan hasil evolusi, tetapi tidak ada item yang secara kuat memaksa mutasi skill total."
	}

	if len(majorSkillItems) >= 2 {
		return fmt.Sprintf("Item %s sama-sama cukup kuat untuk memengaruhi skill, jadi skill beast boleh mengalami mutasi gabungan, fusi beberapa efek, perubahan tipe serangan, atau lahirnya skill baru yang mewarisi sifat dari beberapa item sekaligus.", joinWithComma(majorSkillItems))
	}

	if len(majorSkillItems) == 1 {
		return fmt.Sprintf("Item %s memiliki pengaruh kuat pada skill, jadi satu atau lebih skill beast sebaiknya bermutasi, berganti elemen, berubah fungsi, atau diwarisi dari efek dan deskripsi item tersebut.", majorSkillItems[0])
	}

	return fmt.Sprintf("Item %s punya jejak pengaruh pada skill, jadi hasil akhir dapat menambahkan modifikasi ringan, efek samping baru, atau mutasi parsial pada skill beast.", joinWithComma(skillDrivenItems))
}

func itemCanMutateSkills(item web.GenerateEvolveRecipeOpenAIItem) bool {
	for _, effect := range item.Effects {
		if effect.SkillDexID != 0 {
			return true
		}
		if effect.SkillDex.ID != 0 {
			return true
		}
		if strings.TrimSpace(effect.SkillDex.Name) != "" {
			return true
		}
		if containsAny(normalizeInfluenceLabel(effect.Stat), "skill", "cast", "ability", "teknik") {
			return true
		}
	}

	description := normalizeInfluenceLabel(item.Description)
	itemType := normalizeInfluenceLabel(item.Type)

	if containsAny(description, "skill", "ability", "teknik", "jurus", "spell", "mantra", "serangan", "burst", "beam", "slash", "aura", "mode") {
		return true
	}

	if containsAny(itemType, "scroll", "tome", "relic", "artifact", "core", "orb", "weapon", "senjata", "tool", "alat") {
		return true
	}

	return false
}

func containsAny(value string, candidates ...string) bool {
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		if strings.Contains(value, candidate) {
			return true
		}
	}

	return false
}

func isMultiAspectBlend(scored []evolveAttributeScore) bool {
	if len(scored) < 3 {
		return false
	}

	top := scored[0].Score
	third := scored[2].Score
	if third <= 0 {
		return false
	}

	return top-third <= max(2, top/3)
}

func joinTopNames(scored []evolveAttributeScore, limit int) string {
	names := make([]string, 0, min(limit, len(scored)))
	for i := 0; i < len(scored) && i < limit; i++ {
		names = append(names, scored[i].Name)
	}

	return joinWithComma(names)
}

func joinWithComma(values []string) string {
	filtered := make([]string, 0, len(values))
	for _, value := range values {
		cleaned := strings.TrimSpace(value)
		if cleaned == "" {
			continue
		}
		filtered = append(filtered, cleaned)
	}

	return strings.Join(filtered, ", ")
}

func fallbackText(value string, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
