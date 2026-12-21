//! Two frozen rankers. Neither has access to the document grade, gold or row ID.
mod fable;
use anyhow::{Result,ensure};
use std::io::{self,BufRead};
fn reciprocal(rows:&[[f32;5]])->Vec<f32>{
    let mut score=vec![0.;rows.len()];
    for ch in 0..5 {
        let mut order:Vec<_>=(0..rows.len()).filter(|&i|ch==0||rows[i][ch]>0.).collect();
        order.sort_by(|&i,&j| rows[j][ch].total_cmp(&rows[i][ch]));
        let mut rank=1;
        for (n,&i) in order.iter().enumerate(){
            if n>0 && rows[i][ch]!=rows[order[n-1]][ch]{rank=n+1;}
            score[i]+=1./(60.+rank as f32);
        }
    }
    score
}
fn main()->Result<()>{
    for row in io::stdin().lock().lines(){
        let v:Vec<[f32;5]>=serde_json::from_str(&row?)?;
        ensure!(v.len()==235 && v.iter().flatten().all(|x|x.is_finite()));
        let mut a=v.clone();let mut b=v.clone();
        for r in &mut a {r[2..].fill(0.);}
        for r in &mut b {r[3..].fill(0.);}
        let y=[fable::rank(&a),fable::rank(&b),fable::rank(&v),reciprocal(&a),reciprocal(&b),reciprocal(&v)];
        println!("{}",serde_json::to_string(&y)?);
    }
    Ok(())
}
#[cfg(test)]mod tests{
 use super::*;
 #[test]fn ties_do_not_depend_on_file_order(){
    for f in [reciprocal,fable::rank]{
        let x=[[0.6,0.2,0.6,0.,0.],[0.6,0.2,0.6,0.,0.],[0.6,0.2,0.6,1.,0.]];
        let y=f(&x);assert_eq!(y[0],y[1]);assert!(y[2]>y[0]);
        let mut z=x;z.reverse();assert!(f(&z).into_iter().rev().eq(y));
    }
 }
}