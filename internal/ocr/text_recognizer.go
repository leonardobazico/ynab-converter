package ocr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
)

const (
	pythonVersion      = "3.12"
	rapidOCRVersion    = "3.10.1"
	onnxRuntimeVersion = "1.32.0"
	// use_cls=False: the text angle classifier flips struck-through text upside down, reading "-0,00 €" as "300'0-".
	recognizeScript = `import json, sys
from PIL import Image
from rapidocr import RapidOCR
width = Image.open(sys.argv[1]).width
result = RapidOCR()(sys.argv[1], use_cls=False)
lines = [
    {"text": text, "left": float(min(x for x, _ in box)) / width, "right": float(max(x for x, _ in box)) / width}
    for text, box in zip(result.txts or (), result.boxes if result.boxes is not None else ())
]
print(json.dumps(lines))`
)

// TextLine is a line of recognized text; Left and Right are its horizontal edges as fractions of the image width.
type TextLine struct {
	Text  string  `json:"text"`
	Left  float64 `json:"left"`
	Right float64 `json:"right"`
}

type recognizeFunc func(ctx context.Context, imagePath string) ([]TextLine, error)

// TextRecognizer reads the text lines of an image, top to bottom and left to right.
type TextRecognizer struct {
	recognize recognizeFunc
}

func (recognizer TextRecognizer) RecognizeLines(ctx context.Context, imagePath string) ([]TextLine, error) {
	return recognizer.recognize(ctx, imagePath)
}

// NewTextRecognizer runs RapidOCR through uv, which installs the pinned Python packages on first use.
func NewTextRecognizer() TextRecognizer {
	return TextRecognizer{recognize: recognizeWithRapidOCR}
}

func CreateNull(lines []TextLine) TextRecognizer {
	return TextRecognizer{recognize: func(context.Context, string) ([]TextLine, error) {
		return lines, nil
	}}
}

func recognizeWithRapidOCR(ctx context.Context, imagePath string) ([]TextLine, error) {
	if _, err := os.Stat(imagePath); err != nil {
		return nil, fmt.Errorf("fail to open file: %w", err)
	}

	// #nosec G204 -- the arguments are constants and the image path, which the script receives as data
	command := exec.CommandContext(ctx, "uv", "run", "--no-project", "--quiet",
		"--python", pythonVersion,
		"--with", "rapidocr=="+rapidOCRVersion,
		"--with", "onnxruntime=="+onnxRuntimeVersion,
		"python", "-c", recognizeScript, imagePath)
	var stderr bytes.Buffer
	command.Stderr = &stderr

	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("fail to recognize text in %s: %w\n%s", imagePath, err, stderr.String())
	}

	lines := []TextLine{}
	if err := json.Unmarshal(output, &lines); err != nil {
		return nil, fmt.Errorf("fail to decode recognized text of %s: %w", imagePath, err)
	}

	return lines, nil
}
