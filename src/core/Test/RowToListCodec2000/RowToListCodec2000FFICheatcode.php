<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        return function ($n) {
            $id = 11;
            $active = true;
            $priority = 5;
            $hasBonus = true;
            $bonus = 19;
            $score = 42;
            $delta = 9;
            $cap = 500;
            $tag = 3;
            $acc = 0;

            for ($i = 0; $i < $n; $i++) {
                $d = ($i * 5 + 1) % 53;
                $nId = ($id + $d + 3) % 1000003;
                $nTag = ($tag + $d + 3) % 1000003;
                $nActive = (($d & 1) === 1) ? !$active : $active;
                $nPriority = ($priority + $d + 3) % 1000003;
                if (!$hasBonus) {
                    $nHasBonus = true;
                    $nBonus = $d % 97;
                } elseif ((($bonus + $d) % 7) === 0) {
                    $nHasBonus = false;
                    $nBonus = 0;
                } else {
                    $nHasBonus = true;
                    $nBonus = ($bonus + $d + 5) % 251;
                }
                $nScore = ($score + $d + 3) % 1000003;
                $nDelta = ($delta + $d + 3) % 1000003;
                $nCap = ($cap + $d + 3) % 1000003;

                $same = (
                    $id === $nId
                    && $active === $nActive
                    && $priority === $nPriority
                    && $hasBonus === $nHasBonus
                    && $bonus === $nBonus
                    && $score === $nScore
                    && $delta === $nDelta
                    && $cap === $nCap
                    && $tag === $nTag
                ) ? 1 : 0;

                $id = $nId;
                $active = $nActive;
                $priority = $nPriority;
                $hasBonus = $nHasBonus;
                $bonus = $nBonus;
                $score = $nScore;
                $delta = $nDelta;
                $cap = $nCap;
                $tag = $nTag;

                $hBonus = $hasBonus
                    ? (((($bonus * 31 + 17) % 1000003) * 3 + 11) % 1000003)
                    : 7;
                $hActive = $active ? 1231 : 1237;

                $hf = (17 * 37 + (8 * 131 + ($priority * 31 + 17) % 1000003) % 1000003) % 1000003;
                $hf = ($hf * 37 + (5 * 131 + $hBonus) % 1000003) % 1000003;
                $hf = ($hf * 37 + (6 * 131 + $hActive) % 1000003) % 1000003;

                $hm = (17 * 37 + (5 * 131 + ($score * 31 + 17) % 1000003) % 1000003) % 1000003;
                $hm = ($hm * 37 + (5 * 131 + ($delta * 31 + 17) % 1000003) % 1000003) % 1000003;
                $hm = ($hm * 37 + (3 * 131 + ($cap * 31 + 17) % 1000003) % 1000003) % 1000003;

                $hp = (17 * 37 + (3 * 131 + ($tag * 31 + 17) % 1000003) % 1000003) % 1000003;
                $hp = ($hp * 37 + (7 * 131 + $hm) % 1000003) % 1000003;
                $hp = ($hp * 37 + (2 * 131 + ($id * 31 + 17) % 1000003) % 1000003) % 1000003;
                $hp = ($hp * 37 + (5 * 131 + $hf) % 1000003) % 1000003;

                $acc = ($acc + $hp + $same) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
