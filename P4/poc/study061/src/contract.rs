#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Grade { C, S, O, Review }
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Basis { Model, RuleSupported, OpenContrast, Conflict, Fallback }
#[derive(Debug, Clone, Copy)]
pub struct Signals {
    pub old: Grade,       // original S-RoBERTa three-way proposal, C/S/O
    pub protection: f32,  // new binary logistic logit, >=0 means protected
    pub tier: f32,        // protected-only C vs S logit, >=0 means C
    pub open: f32,        // pair model signed score MINUS calibration threshold; >0 supports normal O
    pub rule: Grade,      // ONLY rank-1 agency criterion's grade, always C/S
    pub nli: [u8;3],      // [target,actual detail,current state], b'E' entailment, b'N' neutral, b'X' contradiction
    pub floor: Grade,     // highest confirmed original regex/common graph floor or O (no direct proof)
    pub ceiling: Grade,   // highest verified or possible original rule alert or O
    pub caution: bool,    // extra compound role signal in text, can veto a release, not independently verified
}
#[derive(Debug, Clone, Copy)]
pub struct Pick { pub grade:Grade, pub basis:Basis }