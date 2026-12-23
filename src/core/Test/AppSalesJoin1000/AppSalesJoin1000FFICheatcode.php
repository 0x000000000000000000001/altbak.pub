<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $pId = [];
        $pCat = [];
        $pPrice = [];
        $pMargin = [];
        for ($i = 0; $i < 100; $i++) {
            $cost = 20 + (($i * 19 + 5) % 180);
            $price = $cost + 10 + (($i * 13) % 90);
            $pId[$i] = $i;
            $pCat[$i] = $i % 10;
            $pPrice[$i] = $price;
            $pMargin[$i] = $price - $cost;
        }
        $sProdId = [];
        $sRegion = [];
        $sQty = [];
        for ($i = 0; $i < $size; $i++) {
            $sProdId[$i] = ($i * 37 + 11) % 120;
            $sRegion[$i] = ($i * 7 + 3) & 7;
            $sQty[$i] = 1 + (($i * 5) % 12);
        }

        return function ($count) use ($pId, $pCat, $pPrice, $pMargin, $sProdId, $sRegion, $sQty) {
            $prodCat = [];
            $prodPrice = [];
            $prodMargin = [];
            for ($i = 0; $i < 100; $i++) {
                $id = $pId[$i];
                $prodCat[$id] = $pCat[$i];
                $prodPrice[$id] = $pPrice[$i];
                $prodMargin[$id] = $pMargin[$i];
            }

            $gRev = [];
            $gProf = [];
            $gUnits = [];
            for ($i = 0; $i < $count; $i++) {
                $pid = $sProdId[$i];
                if (!isset($prodCat[$pid])) {
                    continue;
                }
                $gk = ($sRegion[$i] << 32) | ($prodCat[$pid] & 0xFFFFFFFF);
                $q = $sQty[$i];
                if (isset($gRev[$gk])) {
                    $gRev[$gk] += $q * $prodPrice[$pid];
                    $gProf[$gk] += $q * $prodMargin[$pid];
                    $gUnits[$gk] += $q;
                } else {
                    $gRev[$gk] = $q * $prodPrice[$pid];
                    $gProf[$gk] = $q * $prodMargin[$pid];
                    $gUnits[$gk] = $q;
                }
            }

            // Sort keys ascending (region, cat) first, then stable sort by profit descending.
            \ksort($gProf, \SORT_NUMERIC);
            \arsort($gProf, \SORT_NUMERIC);
            $acc = 0;
            foreach ($gProf as $gk => $prof) {
                $acc = ($acc * 31 + $gRev[$gk] + $prof * 3 + $gUnits[$gk]) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
