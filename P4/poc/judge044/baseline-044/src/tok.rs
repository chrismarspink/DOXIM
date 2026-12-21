use std::collections::HashMap;
use unicode_general_category::{get_general_category as gc, GeneralCategory::*};


type Dict = HashMap<String, usize>;

const PROMPT: &str =
    "다음 공공기관 문서의 보안 등급(C 기밀 / S 민감 / O 공개)을 판정한다.\n[문서]\n";
fn split(c: char) -> bool {
    c.is_ascii_punctuation()
        || matches!(
            gc(c),
            ConnectorPunctuation
                | DashPunctuation
                | ClosePunctuation
                | OpenPunctuation
                | InitialPunctuation
                | FinalPunctuation
                | OtherPunctuation
        )
        || matches!(c as u32,0x4e00..=0x9fff|0x3400..=0x4dbf|0xf900..=0xfaff|0x20000..=0x2fa1f)
}
fn gap(c: char) -> bool {
    c.is_whitespace() || c.is_control() || gc(c) == Format || c == '\u{fffd}'
}
fn tokenize(text: &[char], dict: &Dict) -> Vec<(i64, usize, usize)> {
    let mut ids = vec![];
    let mut i = 0;
    'outer: while i < text.len() {
        if gap(text[i]) {
            i += 1;
            continue;
        }
        if text[i] == '[' {
            for token in ["[UNK]", "[CLS]", "[PAD]", "[MASK]", "[SEP]"] {
                if text[i..]
                    .iter()
                    .take(token.len())
                    .copied()
                    .eq(token.chars())
                {
                    ids.push((dict[token] as i64, i, i + token.len()));
                    i += token.len();
                    continue 'outer;
                }
            }
        }
        let mut j = i + 1;
        if !split(text[i]) {
            while j < text.len() && !split(text[j]) && !gap(text[j]) {
                j += 1
            }
        }
        let mut p = i;
        let prev = ids.len();
        if j - i <= 100 {
            while p < j {
                let mut found = false;
                for k in (p + 1..=j).rev() {
                    let mut tok = if p > i {
                        "##".to_string()
                    } else {
                        String::new()
                    };
                    tok.extend(&text[p..k]);
                    if let Some(&id) = dict.get(tok.as_str()) {
                        ids.push((id as i64, p, k));
                        p = k;
                        found = true;
                        break;
                    }
                }
                if !found {
                    break;
                }
            }
        }
        if p != j {
            ids.truncate(prev);
            ids.push((1, i, j))
        }
        i = j
    }
    ids
}
