package utils

import (
	"errors"
	"regexp"

	"github.com/raihaninkam/gin/internals/models"
)

func ValidateBody(body models.Body) error {
	re, err := regexp.Compile("^[a-zA-Z0-9._%+]+@[a-zA-Z0-9.]+[A-Za-z]{2,}$")
	if err != nil {
		return err
	}
	if isMatch := re.Match([]byte(body.Email)); !isMatch {
		return errors.New("format email tidak sesuai")
	}
	rg, er := regexp.Compile("^[A-Za-z0-9!@#$%^&*()_+]{8,}$")
	if er != nil {
		return er
	}
	if pwdIsMatch := rg.Match([]byte(body.Password)); !pwdIsMatch {
		return errors.New("password harus terdiri dari 1 huruf besar, 1 huruf kecil, karakter spesial !@#$%^&*()_+ dan panjang karakter minimal 8")
	}
	return nil
}
