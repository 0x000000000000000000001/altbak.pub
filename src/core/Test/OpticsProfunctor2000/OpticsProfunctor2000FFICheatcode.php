<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $initBases = [];
        $initTaxes = [];
        $initQtys = [];
        for ($j = 0; $j < 6; $j++) {
            $k = $j + 1;
            $initBases[$j] = 50 + $k * 17;
            $initTaxes[$j] = ($k * 7 + 3) % 41;
            $initQtys[$j] = ($k % 5) + 1;
        }
        $initRegion = 7;
        $initPriority = 3;
        $initHasPrimary = true;
        $initPrimaryBase = 50;
        $initPrimaryDiscTag = 2;
        $initPrimaryDiscVal = 10;

        return function ($n) use (
            $initBases,
            $initTaxes,
            $initQtys,
            $initRegion,
            $initPriority,
            $initHasPrimary,
            $initPrimaryBase,
            $initPrimaryDiscTag,
            $initPrimaryDiscVal
        ) {
            $bases = $initBases;
            $taxes = $initTaxes;
            $qtys = $initQtys;
            $region = $initRegion;
            $priority = $initPriority;
            $hasPrimary = $initHasPrimary;
            $pBaseVal = $initPrimaryBase;
            $pDiscTag = $initPrimaryDiscTag;
            $pDiscVal = $initPrimaryDiscVal;
            $tmpTax = [0, 0, 0, 0, 0, 0];
            $acc = 0;

            for ($i = 0; $i < $n; $i++) {
                $priority = ($priority + $i * 3 + 1) % 1009;
                $region = ($priority + $i) % 97;
                if ($hasPrimary) {
                    $pBaseVal = ($pBaseVal + $region + 7) % 1000003;
                    if ($pDiscTag === 2) {
                        $pDiscVal = ($pDiscVal + 5) % 251;
                    }
                }
                $flatVal = ($hasPrimary && $pDiscTag === 2) ? $pDiscVal : 0;
                for ($j = 0; $j < 6; $j++) {
                    $bases[$j] = ($bases[$j] + $flatVal + 1) % 1000003;
                }
                $ok = true;
                $checkFail = ($i & 15) === 15;
                for ($j = 0; $j < 6; $j++) {
                    $t = $taxes[$j];
                    if ($checkFail && ($t % 5) === 0) {
                        $ok = false;
                        break;
                    }
                    $tmpTax[$j] = ($t + 1) % 503;
                }
                if ($ok) {
                    for ($j = 0; $j < 6; $j++) {
                        $taxes[$j] = $tmpTax[$j];
                    }
                }
                $baseSum = 0;
                $qtySum = 0;
                for ($j = 0; $j < 6; $j++) {
                    $baseSum += $bases[$j];
                    $qtySum += $qtys[$j];
                }
                $pBase = $hasPrimary ? $pBaseVal : 0;
                $acc = ($acc + $baseSum + $qtySum * 3 + $pBase + $priority + $flatVal) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
