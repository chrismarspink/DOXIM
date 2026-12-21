use aho_corasick::AhoCorasick;
use anyhow::{ensure, Result};
use doxim_p4_044::*;
use regex::Regex;
use serde::Deserialize;
use std::collections::{BTreeMap, BTreeSet};
use unicode_normalization::UnicodeNormalization;

#[derive(Deserialize)]
struct Rule {
    id: String,
    g: String,
    check: String,
    cat: String,
    p: String,
}
pub struct Direct {
    rules: Vec<(Rule, Regex)>,
    fixed: Vec<Rule>,
    ac: AhoCorasick,
}
const LIMIT: usize = 100000;
fn valid(check: &str, s: &str) -> bool {
    if check.is_empty() {
        return true;
    }
    if matches!(check, "confidential" | "secret") {
        return s
            .chars()
            .filter(|c| c.is_ascii_alphabetic())
            .collect::<String>()
            .eq_ignore_ascii_case(check);
    }
    let d: Vec<_> = s.chars().filter_map(|c| c.to_digit(10)).collect();
    match check {
        "luhn" => {
            d.len() == 16
                && d.iter()
                    .rev()
                    .enumerate()
                    .map(|(i, &x)| {
                        if i % 2 == 0 {
                            x
                        } else if x > 4 {
                            2 * x - 9
                        } else {
                            2 * x
                        }
                    })
                    .sum::<u32>()
                    % 10
                    == 0
        }
        "rrn" if d.len() == 13 && (1..=8).contains(&d[6]) => {
            let y = if matches!(d[6], 1 | 2 | 5 | 6) {
                1900
            } else {
                2000
            } + 10 * d[0]
                + d[1];
            let m = (10 * d[2] + d[3]) as usize;
            let day = 10 * d[4] + d[5];
            let leap = y % 4 == 0 && (y % 100 != 0 || y % 400 == 0);
            m > 0
                && m < 13
                && day > 0
                && day
                    <= [
                        0,
                        31,
                        28 + leap as u32,
                        31,
                        30,
                        31,
                        30,
                        31,
                        31,
                        30,
                        31,
                        30,
                        31,
                    ][m]
        }
        _ => false,
    }
}
fn emit(
    r: &mut Receipt,
    src: Stage,
    rule: &str,
    g: &str,
    span: (usize, usize),
    kind: &str,
    owner: Option<String>,
    uncertain: bool,
) -> Result<()> {
    ensure!(r.findings.len() < LIMIT, "evidence capacity");
    let level = match g {
        "S" => Level::S,
        "O" => Level::O,
        _ => Level::C,
    };
    let personal = owner.is_some();
    r.findings.push(Finding {
        key: Anchor {
            part: r.part.id.clone(),
            start: span.0,
            end: span.1,
            kind: kind.to_owned(),
            owner,
        },
        source: src,
        rule: rule.to_owned(),
        level,
        strength: if g == "O" {
            Strength::Observe
        } else if uncertain || g == "REVIEW" {
            Strength::Possible
        } else {
            Strength::Verified
        },
        personal,
    });
    Ok(())
}
impl Direct {
    pub fn new() -> Result<Self> {
        let mut rules = vec![];
        let mut fixed = vec![];
        for x in serde_json::from_str::<Vec<Rule>>(include_str!("../direct.json"))? {
            if x.cat == "REGEX" {
                let re = Regex::new(&x.p)?;
                rules.push((x, re))
            } else {
                fixed.push(x)
            }
        }
        let ac = AhoCorasick::new(fixed.iter().map(|r| r.p.as_str()))?;
        Ok(Self { rules, fixed, ac })
    }
    pub fn scan(&self, t: &str, r: &mut Receipt) -> Result<()> {
        let apply = |r: &mut Receipt, x: &Rule, s: usize, e: usize| -> Result<()> {
            let v = &t[s..e];
            if !valid(&x.check, v) {
                return Ok(());
            }
            let owner = if x.check == "rrn" {
                Some(digest(
                    v.chars().filter(|c| c.is_ascii_digit()).collect::<String>(),
                ))
            } else {
                None
            };
            let k = if owner.is_some() {
                "PERSON_ID"
            } else if x.g == "C" {
                "MARK_OR_RULE"
            } else {
                x.id.as_str()
            };
            emit(
                r,
                Stage::Direct,
                &x.id,
                &x.g,
                (s, e),
                k,
                owner,
                x.cat == "EXACT",
            )
        };
        for (x, re) in &self.rules {
            for m in re.find_iter(t) {
                apply(r, x, m.start(), m.end())?
            }
        }
        for m in self.ac.find_overlapping_iter(t) {
            apply(r, &self.fixed[m.pattern().as_usize()], m.start(), m.end())?
        }
        r.checked.insert(Stage::Direct, t.len());
        Ok(())
    }
}
#[derive(Deserialize)]
struct Relation {
    id: String,
    g: String,
    need: Vec<String>,
}
#[derive(Deserialize)]
struct Pack {
    roles: BTreeMap<String, String>,
    relations: Vec<Relation>,
    aliases: Vec<(String, String)>,
}
pub struct Graph {
    roles: Vec<(String, Regex)>,
    rels: Vec<Relation>,
    split: Regex,
}
impl Graph {
    pub fn new() -> Result<Self> {
        let pack: Pack = serde_json::from_str(include_str!("../graph.json"))?;
        let mut roles = vec![];
        for (k, mut s) in pack.roles {
            // Rust regex has no lookahead. Check the excluded suffixes at each match below.
            for neg in ["(?!검)", "(?!원)", "(?!급|록)"] {
                s = s.replace(neg, "");
            }
            for (a, b) in &pack.aliases {
                if *b == k {
                    s.push('|');
                    s.push_str(&regex::escape(a));
                }
            }
            roles.push((k, Regex::new(&s)?));
        }
        Ok(Self {
            roles,
            rels: pack.relations,
            split: Regex::new(r"[。!?;；\n.]")?,
        })
    }
    pub fn scan(&self, t: &str, r: &mut Receipt) -> Result<()> {
        let mut prev = None;
        let mut offset = 0;
        let mut owners = BTreeSet::new();
        for end in self
            .split
            .find_iter(t)
            .filter(|m| {
                m.as_str() != "." || !t[m.end()..].starts_with(|c: char| c.is_ascii_digit())
            })
            .map(|m| m.end())
            .chain([t.len()])
        {
            let start = offset;
            offset = end;
            let clause = &t[start..end];
            if clause.trim().is_empty() {
                prev = None;
                continue;
            }
            let body = clause.nfkc().collect::<String>();
            let mut atoms = BTreeSet::new();
            let mut ids = BTreeSet::new();
            for (k, re) in &self.roles {
                for m in re.find_iter(&body) {
                    let next = body[m.end()..].chars().next();
                    let last = m.as_str().chars().next_back();
                    if matches!(
                        (last, next),
                        (Some('점'), Some('검'))
                            | (Some('위'), Some('원'))
                            | (Some('등'), Some('급' | '록'))
                    ) {
                        continue;
                    }
                    atoms.insert(k.as_str());
                    if k == "ID" {
                        ids.insert(digest(
                            m.as_str()
                                .split_whitespace()
                                .collect::<String>()
                                .to_lowercase(),
                        ));
                        ensure!(ids.len() <= LIMIT)
                    } else {
                        break;
                    }
                }
            }
            owners.extend(ids.iter().cloned());
            ensure!(owners.len() <= LIMIT);
            if ids.len() > 1 {
                atoms.insert("MULTI");
            }
            let has = |a: &str| atoms.contains(a);
            let mark = has("MARK");
            let active = mark
                && has("DESIGNATE")
                && has("CURRENT")
                && !["CONFLICT", "REVOKED", "FORM", "AMBIGUOUS"]
                    .iter()
                    .any(|a| has(a));
            let value = has("SCORE") || has("RANK");
            let eligible = value && !has("GROUP") && !has("FORM") && !has("CONFLICT") && !mark;
            let same = ids.len() == 1;
            let refer = has("POINTER") || (has("TEST") && body.contains([':', '：', '|']));
            let owner = if eligible && same {
                ids.first().cloned()
            } else if eligible && ids.is_empty() && owners.len() == 1 && refer {
                prev.clone()
            } else {
                None
            };
            if active {
                atoms.insert("ACTIVE");
            }
            if owner.is_some() {
                atoms.insert("PERSON_RESULT");
                atoms.insert(if same { "SAME" } else { "ADJACENT" });
            }
            if value
                && (!ids.is_empty() || refer)
                && owner.is_none()
                && !atoms.contains("GROUP")
                && !atoms.contains("FORM")
            {
                emit(
                    r,
                    Stage::Graph,
                    "UNBOUND",
                    "S",
                    (start, end),
                    "RESULT",
                    None,
                    true,
                )?;
            }
            for rel in &self.rels {
                if rel.need.iter().all(|k| atoms.contains(k.as_str())) {
                    let person = rel.need.iter().any(|k| k == "PERSON_RESULT");
                    emit(
                        r,
                        Stage::Graph,
                        &rel.id,
                        &rel.g,
                        (start, end),
                        if person { "RESULT" } else { "CLAUSE" },
                        if person { owner.clone() } else { None },
                        false,
                    )?;
                }
            }
            prev = if same { ids.first().cloned() } else { None };
        }
        r.checked.insert(Stage::Graph, t.len());
        Ok(())
    }
}
