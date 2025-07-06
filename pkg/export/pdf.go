package export

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/pdfcpu/pdfcpu/pkg/api"
)

var (
	maxRetries int           = 3
	delay      time.Duration = 5 * time.Second
)

func (pkg *Export) PdfDownload(url string) (pdf []byte, err error) {
	for i := 0; i < maxRetries; i++ {
		method := "GET"
		client := &http.Client{}

		req, reqErr := http.NewRequest(method, url, nil)
		if reqErr != nil {
			err = reqErr
			time.Sleep(delay)
			continue
		}

		res, resErr := client.Do(req)
		if resErr != nil {
			err = resErr
			time.Sleep(delay)
			continue
		}

		body, readErr := io.ReadAll(res.Body)
		if readErr != nil {
			err = readErr
			time.Sleep(delay)
			continue
		}

		closeErr := res.Body.Close()
		if closeErr != nil {
			pkg.log.Logrus.Error("failed to close response body", closeErr)
		}

		if res.StatusCode == http.StatusOK {
			return body, nil
		}

		err = fmt.Errorf("unexpected status code: %d, body: %s", res.StatusCode, string(body))
		time.Sleep(delay)
	}

	return nil, fmt.Errorf("failed to download PDF after %d attempts, last error: %v", maxRetries, err)
}

func (pkg *Export) PdfBuild(pdf []byte) (outputPath string, err error) {
	outputPath = "./public/" + uuid.NewString() + ".pdf"

	err = os.WriteFile(outputPath, pdf, 0600)
	if err != nil {
		return
	}

	return
}

func (pkg *Export) PdfMerge(outputPath string, pdfPaths []string) (err error) {
	err = api.MergeCreateFile(pdfPaths, outputPath, false, nil)
	if err != nil {
		err = fmt.Errorf("failed to merge PDF, %v", err)
		return
	}

	for _, pdfPath := range pdfPaths {
		err = os.Remove(pdfPath)
		if err != nil {
			return
		}
	}

	return nil
}
