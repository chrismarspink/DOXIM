//! Extract only nonreversible count summaries. No raw PII values or per-person hashes in output.
#[path="../../judge044/src/detect.rs"] mod detect;
use doxim_p4_044::*;
use anyhow::{Result,ensure};
use std::io::{self,BufRead};
use std::collections::{BTreeMap,BTreeSet};
use serde_json::json;
const PERSONAL: [&str;6]=["P-004","P-005","G-001","G-002","G-003","G-004"];
fn main()->Result<()>{
 let direct=detect::Direct::new()?;
 let graph=detect::Graph::new()?;
 for line in io::stdin().lock().lines(){
  let t:String=serde_json::from_str(&line?)?;
  ensure!(!t.trim().is_empty());
  let mut r=Receipt{part:Part::new("text-1",t.as_bytes()),readable:true,checked:BTreeMap::new(),findings:vec![],issues:vec![]};
  direct.scan(&t,&mut r)?;graph.scan(&t,&mut r)?;
  ensure!(r.issues.is_empty()&&r.checked.get(&Stage::Direct)==Some(&t.len())&&r.checked.get(&Stage::Graph)==Some(&t.len()));
  let mut found:BTreeMap<String,usize>=BTreeMap::new();let mut strong=BTreeSet::new();
  let mut distinct=BTreeSet::new();let mut count=0;
  for v in r.findings{
   *found.entry(v.rule.clone()).or_default()+=1;
   if v.strength==Strength::Verified && v.level!=Level::O {strong.insert(v.rule.clone());}
   if v.source!=Stage::Direct||!PERSONAL.contains(&v.rule.as_str()) {continue;}
   let part=&t[v.key.start..v.key.end];
   let value:String=part.chars().filter(|c| c.is_ascii_alphanumeric()).map(|c|c.to_ascii_uppercase()).collect();
   let typ=if v.rule=="P-005"{"P-004"}else{v.rule.as_str()};
   distinct.insert((typ.to_owned(),value));count+=1;
  }
  println!("{}",json!({"sha256":digest(t.as_bytes()),"rules":found,"verified_rules":strong,"personal_matches":count,"distinct_values":distinct.len()}));
 }
 Ok(())
}