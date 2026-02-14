package handler

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"
	"user-service/config"
	"user-service/internal/adapter/handler/response"
	"user-service/internal/adapter/storage"
	"user-service/internal/core/service"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

type UploadImageInterface interface {
	UploadImage(c echo.Context) error
}

type uploadImageStruct struct {
	storageHandler storage.SupabaseInterface
}

func (u *uploadImageStruct) UploadImage(c echo.Context) error {
	var resp = response.DefaultResponse{}

	file, err := c.FormFile("image")
	if err != nil {
		log.Errorf("[UploadImage-1] Upload Image: %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}
	// buka file yang diupload
	src, err := file.Open()
	if err != nil {
		log.Errorf("[UploadImage-2] Upload Image: %v", err)
		resp.Message = "failed to open image file"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}
	defer src.Close()

	fileBuffer := new(bytes.Buffer)
	_, err = io.Copy(fileBuffer, src)
	if err != nil {
		log.Errorf("[UploadImage-3] Upload Image: %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}

	newfileName := fmt.Sprintf("%s_%d%s", uuid.New().String(), time.Now().Unix(), getExtension(file.Filename))
	uploadPath := fmt.Sprintf("uploads/%s", newfileName)

	// Create a new reader from buffer bytes
	fileReader := bytes.NewReader(fileBuffer.Bytes())
	url, err := u.storageHandler.UploadFile(uploadPath, fileReader)
	if err != nil {
		log.Errorf("[UploadImage-4] Upload Image: %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}
	resp.Message = "image uploaded successfully"
	resp.Data = map[string]string{"image_url": url}

	return c.JSON(http.StatusOK, resp)
}

func getExtension(filename string) string {
	// cari posisi titik terakhir untuk mendapatkan ekstensi
	for i := len(filename) - 1; i >= 0; i-- {
		if filename[i] == '.' {
			return filename[i:]
		}
	}
	return ""
}

// konstruktor untuk membuat instance dari uploadImageStruct
func NewUploadImage(e *echo.Echo, userService service.UserServiceInterface, cfg *config.Config, storageHandler storage.SupabaseInterface, jwtService service.JwtServiceInterface) UploadImageInterface {
	res := &uploadImageStruct{
		storageHandler: storageHandler,
	}
	return res
}
