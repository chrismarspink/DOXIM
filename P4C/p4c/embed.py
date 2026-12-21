"""S-RoBERTa 문장 벡터. P4와 같은 ONNX 모델과 토크나이저를 쓰고, 채우기와 자르기는 하지 않는다.

모델이 문장 벡터(sentence_embedding)를 직접 내면 그대로 쓰고, 토큰 벡터(last_hidden_state)만 내면 평균한다.
"""
import numpy as np

MAX_TOKENS = 512


class Embedder:
    def __init__(self, model_path, tokenizer_path):
        import onnxruntime as ort
        from tokenizers import Tokenizer

        options = ort.SessionOptions()
        options.intra_op_num_threads = options.inter_op_num_threads = 1
        self.session = ort.InferenceSession(str(model_path), sess_options=options, providers=["CPUExecutionProvider"])
        self.pooled = "sentence_embedding" in [o.name for o in self.session.get_outputs()]
        self.tokenizer = Tokenizer.from_file(str(tokenizer_path))
        self.tokenizer.no_padding()
        self.tokenizer.no_truncation()

    def __call__(self, texts):
        vectors = []
        for text in texts:
            ids = self.tokenizer.encode(text).ids
            if not text.strip() or not 2 < len(ids) <= MAX_TOKENS:
                raise ValueError("complete short text required")
            feed = np.asarray([ids], dtype="int64")
            inputs = dict(input_ids=feed, attention_mask=np.ones_like(feed))
            if self.pooled:
                vectors.append(self.session.run(["sentence_embedding"], inputs)[0][0])
            else:
                vectors.append(self.session.run(["last_hidden_state"], inputs)[0][0].mean(axis=0))
        return np.stack(vectors)
