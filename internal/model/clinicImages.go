package model

type ClinicImage struct {
	Src string
	Alt string
}

func GetClinicImages() []ClinicImage {
	return []ClinicImage{
		{Src: "/public/images-clinic/IMG_3688.jpg", Alt: "Foto Clinica Torrealba"},
		{Src: "/public/images-clinic/IMG_3596.jpg", Alt: "Foto Clinica Torrealba"},
		{Src: "/public/images-clinic/IMG_3558.jpg", Alt: "Foto Clinica Torrealba"},
		{Src: "/public/images-clinic/IMG_3643.jpg", Alt: "Foto Clinica Torrealba"},
		{Src: "/public/images-clinic/IMG_3791.jpg", Alt: "Foto Clinica Torrealba"},
		{Src: "/public/images-clinic/IMG_3519.jpg", Alt: "Foto Clinica Torrealba"},
		{Src: "/public/images-clinic/IMG_3709.jpg", Alt: "Foto Clinica Torrealba"},
		{Src: "/public/images-clinic/IMG_3775.jpg", Alt: "Foto Clinica Torrealba"},
		{Src: "/public/images-clinic/IMG_3761.jpg", Alt: "Foto Clinica Torrealba"},
		{Src: "/public/images-clinic/IMG_3751OK.jpg", Alt: "Foto Clinica Torrealba"},
		{Src: "/public/images-clinic/IMG_3867.jpg", Alt: "Foto Clinica Torrealba"},
	}
}
