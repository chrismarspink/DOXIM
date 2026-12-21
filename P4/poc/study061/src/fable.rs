pub fn choose(s: &Signals) -> Pick {
    // 철학: C/S→O 오판을 최악으로 보고, 보호 신호는 명시적 교차 반증으로만 기각한다.
    // 검색 1위 규정은 NLI 3축 함의(EEE)일 때만 단독 근거로 승격(378 역류 방지),
    // old=O라도 2축 함의+보호 헤드가 겹치면 규정 등급으로 올린다(794/713 교훈).
    // 취약점: NLI 전축 중립(NNN)인 신종 보호문서가 open 양수까지 받으면 O로 샐 수 있다.
    fn sev(g: Grade) -> u8 {
        match g { Grade::C => 3, Grade::S => 2, Grade::Review => 1, Grade::O => 0 }
    }

    let e = s.nli.iter().filter(|&&c| c == b'E').count();
    let x = s.nli.iter().any(|&c| c == b'X');
    let prot = s.protection >= 0.0;           // 부호만 사용: 임계값 남발 금지
    let tier_g = if s.tier >= 0.0 { Grade::C } else { Grade::S };
    let open_o = s.open > 0.0;                // 보정 이미 반영된 값, 양수=일반 지지

    let mut pick = if e == 3 && !x {
        // 규정 3축 완전 함의: 규정 등급. 단, 모델 합의가 더 민감하면 그쪽을 우선.
        if s.rule == Grade::S && s.old == Grade::C && prot && tier_g == Grade::C {
            Pick { grade: Grade::C, basis: Basis::Model }
        } else {
            Pick { grade: s.rule, basis: Basis::RuleSupported }
        }
    } else if s.old != Grade::O {
        // 모델이 보호 판단: 검증 안 된 검색 유사성으로 뒤집지 않는다(378 교훈).
        if prot {
            // C/S 세분 교정은 tier·규정·NLI 최소 1축이 삼각 일치할 때만.
            let g = if tier_g != s.old && s.rule == tier_g && e >= 1 && !x {
                tier_g
            } else {
                s.old
            };
            Pick { grade: g, basis: Basis::Model }
        } else if open_o && e == 0 {
            // 보호 헤드 음수 + open 일반 지지 + 규정 무지지: 정면 충돌 → 판단 불가.
            Pick { grade: Grade::Review, basis: Basis::Conflict }
        } else {
            // 반증이 불완전하면 과소보호를 피해 모델 추천 유지.
            Pick { grade: s.old, basis: Basis::Model }
        }
    } else {
        // old=O: 자료 부족(N)만으로 O 확정 금지. 부분 함의/보호 헤드로 재평가.
        if e >= 2 && prot {
            // 794(NEE)·713(EEN)형 회수: 2축 함의 + 보호 헤드 → 규정 등급 승격.
            Pick { grade: s.rule, basis: Basis::Model }
        } else if e >= 2 {
            Pick { grade: Grade::Review, basis: Basis::Conflict }
        } else if prot && !open_o {
            // 규정 근거는 약하나 보호 헤드 지지: 세부 등급은 tier로 추정.
            Pick { grade: tier_g, basis: Basis::Model }
        } else if prot && open_o {
            Pick { grade: Grade::Review, basis: Basis::Conflict }
        } else if open_o && e == 0 {
            // 세 모델 축(old, protection, open)이 모두 일반 지지 → 과잉보호 억제.
            Pick { grade: Grade::O, basis: Basis::OpenContrast }
        } else if e == 1 && !x {
            // 내용과 다른 1축만 지지: 기존 설계대로 유보.
            Pick { grade: Grade::Review, basis: Basis::Conflict }
        } else {
            Pick { grade: Grade::O, basis: Basis::Model }
        }
    };

    // caution은 미검증 복합 역할 신호: open 양성 확증 없는 O 방출에만 거부권.
    if pick.grade == Grade::O && s.caution && !open_o {
        pick = Pick { grade: Grade::Review, basis: Basis::Conflict };
    }

    // 확정된 floor 밑으로 추천하지 않는다(호스트도 올리지만 근거를 명시).
    if sev(s.floor) >= sev(Grade::S) {
        if pick.grade == Grade::Review || sev(s.floor) > sev(pick.grade) {
            // 확정 증거가 이미 S/C면 Review도 오답이므로 floor 등급으로 수렴.
            pick = Pick { grade: s.floor, basis: Basis::Fallback };
        }
    }

    // ceiling(미확정 상향 신호)에 따른 최종 Review 승격은 호스트 후처리에 위임.
    let _ = s.ceiling;
    pick
}