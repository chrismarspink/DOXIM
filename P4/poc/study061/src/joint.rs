//! Frozen-input offline replay. No label or row identifier goes to either function.
mod contract;
pub use contract::*;
mod codex { use super::*; include!("joint_codex.rs"); }
mod fable { use super::*; include!("joint_fable.rs"); }
#[path="../../judge044/src/detect.rs"] mod detect;
#[path="../../study060/src/anchors.rs"] mod anchors;
use anyhow::{ensure,Result};
use doxim_p4_044::*;
use serde::Deserialize;
use serde_json::json;
use std::{collections::BTreeMap,io::{self,BufRead}};
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Input {text:String,old:String,rule:String,nli:String,protection:f32,tier:f32,open:f32}
fn grade(g:&str)->Grade{match g{"C"=>Grade::C,"S"=>Grade::S,_=>Grade::O}}
fn name(g:Grade)->&'static str{match g{Grade::C=>"C",Grade::S=>"S",Grade::O=>"O",Grade::Review=>"REVIEW"}}
fn weight(g:Grade)->u8{match g{Grade::C=>2,Grade::S=>1,_=>0}}
fn lvl(v:Level)->Grade{match v{Level::C=>Grade::C,Level::S=>Grade::S,_=>Grade::O}}
// Only direct and common verified facts contribute a floor. Similarity never does.
fn guard(s:&Signals,g:Grade)->Grade{
 if g==Grade::Review{return g}
 let safe=if weight(g)<weight(s.floor){s.floor}else{g};
 if weight(safe)<weight(s.ceiling){Grade::Review}else{safe}
}
fn arm(s:&Signals,method:&str,direct:bool)->Pick{
 use Grade::*;
 use Basis::*;
 let fire=match method{"base"|"open"=>s.old!=O,_=>s.protection>=0.};
 let strong_o=s.open>0.0&&s.nli[1]!=b'E'&&s.ceiling==O&&!s.caution;
 let use_o=matches!(method,"open"|"both"|"independent"|"document"|"safe");
 let conflict=(s.old!=O)!=(s.protection>=0.);
 let mut hit=fire;
 if use_o&&strong_o{hit=false}
 if method=="safe"{hit=if conflict{!strong_o}else{fire}}
 let tier=if s.tier>=0.{C}else{S};
 if s.nli==*b"EEE"&&(hit||!direct){
  return Pick{grade:if method=="document"{tier}else{s.rule},basis:if method=="document"{Model}else{RuleSupported}}
 }
 if hit{return Pick{grade:if matches!(method,"independent"|"document"){tier}else{s.rule},basis:Model}}
 if !direct&&s.nli[1]==b'E'&&(s.nli[0]==b'E'||s.nli[2]==b'E'){
  return Pick{grade:Review,basis:Conflict}
 }
 Pick{grade:O,basis:if use_o&&strong_o{OpenContrast}else{Model}}
}
fn main()->Result<()>{
 let direct=detect::Direct::new()?;let graph=detect::Graph::new()?;let extra=anchors::Filter::new()?;
 for line in io::stdin().lock().lines(){
 let q:Input=serde_json::from_str(&line?)?;
 ensure!(!q.text.trim().is_empty()&&matches!(q.old.as_str(),"C"|"S"|"O")&&matches!(q.rule.as_str(),"C"|"S"));
 ensure!(q.nli.len()==3&&q.nli.bytes().all(|v|b"ENX".contains(&v)));
 ensure!(q.open.is_finite()&&q.tier.is_finite()&&q.protection.is_finite());
 let mut r=Receipt{part:Part::new("text-1",q.text.as_bytes()),readable:true,checked:BTreeMap::new(),findings:vec![],issues:vec![]};
 direct.scan(&q.text,&mut r)?;graph.scan(&q.text,&mut r)?;
 ensure!(r.issues.is_empty()&&r.checked.get(&Stage::Direct)==Some(&q.text.len())&&r.checked.get(&Stage::Graph)==Some(&q.text.len()));
 let original=r.findings.iter().any(|z|z.source==Stage::Direct&&z.level!=Level::O);
 let floor=r.findings.iter().filter(|v|v.strength==Strength::Verified).map(|v|v.level).max().unwrap_or(Level::O);
 let ceiling=r.findings.iter().filter(|v|v.strength!=Strength::Observe).map(|v|v.level).max().unwrap_or(Level::O);
 let s=Signals{old:grade(&q.old),protection:q.protection,tier:q.tier,open:q.open,rule:grade(&q.rule),nli:q.nli.as_bytes().try_into().unwrap(),floor:lvl(floor),ceiling:lvl(ceiling),caution:!extra.scan(&q.text).is_empty()};
 let mut result=BTreeMap::new();

 for variant in ["full","no_nli","no_open","no_new","no_both","no_nli_open","no_extra","flip_tier","plain"] {
   let mut z=s;
   if matches!(variant,"no_nli"|"no_nli_open"|"plain") {z.nli=*b"NNN";}
   if matches!(variant,"no_open"|"no_both"|"no_nli_open"|"plain"){z.open=-1.;}
   if matches!(variant,"no_new"|"no_both"|"plain"){z.protection=if z.old==Grade::O{-1.}else{1.};}
   if matches!(variant,"no_extra"|"plain"){z.caution=false;}
   if variant=="flip_tier"{z.tier=if z.tier>=0.0{-1.}else{1.};}
   for k in ["codex","fable","safe"]{
    let p=match k {"codex"=>codex::choose(&z),"fable"=>fable::choose(&z),_=>arm(&z,"safe",original)};
    ensure!(!matches!(p.basis,Basis::RuleSupported)||z.nli==*b"EEE");
    let g=guard(&z,p.grade);
    result.insert(format!("{k}_{variant}"),json!({"proposal":name(p.grade),"grade":name(g),"basis":format!("{:?}",p.basis)}));
   }
 }
 println!("{}",json!({"floor":name(s.floor),"ceiling":name(s.ceiling),"alert":s.caution,"variants":result}));
 }
 Ok(())
}
#[cfg(test)] mod tests{
 use super::*;
 #[test] fn shared_invariants(){
  use Grade::*;
  for fl in [O,S,C]{for top in [O,S,C]{if weight(fl)>weight(top){continue}
  for old in [O,S,C]{for rule in [C,S]{for pa in [-1.,1.]{for tier in [-1.,1.]{for open in [-1.,1.]{for caution in [true,false]{
   for i in 0..27 {let choices=b"ENX";let s=Signals{old,rule,protection:pa,tier,open,floor:fl,ceiling:top,caution,nli:[choices[i/9],choices[i/3%3],choices[i%3]]};
    for pick in [codex::choose(&s),fable::choose(&s)]{
     assert!(!matches!(pick.basis,Basis::RuleSupported)||s.nli==*b"EEE");
     let g=guard(&s,pick.grade);
     assert!(g==Review||weight(g)>=weight(top));
    }
   }
  }}}}}}}}
 }
}