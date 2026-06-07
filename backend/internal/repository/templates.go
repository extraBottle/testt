package repository

func templateProfileID(mode string) string {
	switch mode {
	case "senior":
		return "profile-senior"
	case "student":
		return "profile-student"
	case "parent":
		return "profile-parent"
	default:
		return "profile-guest"
	}
}
