# Third-party artifacts

The Windows build uses local copies of the following artifacts. This list describes attribution and provenance. It does not grant additional rights in the DOXIM code or training data.

- **Korean language model** — DocSim Lite kel-tiny, a fine-tuned and quantized model based on [KoELECTRA small v3](https://github.com/monologg/KoELECTRA), Jangwon Park, Apache-2.0 for the upstream base. The original distribution notice is preserved in [engine/NOTICE.txt](engine/NOTICE.txt). Classifier weights and the short feature dictionary are included. Training documents are excluded.
- **Entity model** — [atonlee/koelectra-ko-pii-ner](https://huggingface.co/atonlee/koelectra-ko-pii-ner). Quantized ONNX conversion, Apache-2.0. See [conversion notice](engine/NOTICE) and [manifest](engine/manifest.json).
- **OCR** — [RapidOCR model attribution](https://github.com/RapidAI/RapidOCR/blob/main/python/MODEL_LICENSES.md). The upstream PP-OCRv5 models are from [PaddleOCR](https://github.com/PaddlePaddle/PaddleOCR), copyright Baidu and the applicable PaddleOCR rights holders, Apache-2.0. RapidOCR converts them for ONNX use. The copies from RapidAI/RapidOCR v3.10.0 were renamed from ch_PP-OCRv5_det_mobile.onnx and korean_PP-OCRv5_rec_mobile.onnx to det.onnx and rec.onnx with unchanged model bytes. No upstream endorsement is implied.
- **ONNX Runtime and PDFium** — See [runtime notices](engine/NOTICE.txt) and [PDFium notices](engine/pdfium-notices). The preserved notice bundle also lists components from earlier distributions.
- **Go dependencies** — The source modules reference golang.org/x/text. Consult the module license in its distribution.

The [Apache License 2.0](Apache-2.0.txt) applies to the corresponding third-party works.
