package helpers //package must always be named after the parent folder

// Camel Casing - example: camelCasing, hiMyNameIsNathan
// Pascal Casing - example: PascalCasing, HiMyNameIsNathan
// Snake Casing - example: snake_casing, hi_my_name_is_nathan

// Garbage Collector (GC) - A piece of technology that ensures that allocated resources are used efficiently and unallocated resources are CLEANED UP.

// Semantics points to the logics of the code
// Syntax are rules, example: var userName string = 15 is wrong because you cant assign a number to a string

// Explicit Typing: var isAGrade bool = studentScore > 69.
// Implicit Typing: isAGrade := studentScore > 69.

func GradeCalculator(studentScore float64) string { // This function will give you a string output
	if studentScore > 100 || studentScore < 0 {
		return "ERROR! Invalid grade"
	} else {
		isAGrade := studentScore > 69.99
		isBGrade := studentScore > 59.99 && studentScore < 70
		isCGrade := studentScore > 49.99 && studentScore < 60
		isDGrade := studentScore > 40 && studentScore < 50

		if isAGrade {
			return "A"
		} else if isBGrade {
			return "B"
		} else if isCGrade {
			return "C"
		} else if isDGrade {
			return "D"
		} else {
			return "F"
		}
	}
}
