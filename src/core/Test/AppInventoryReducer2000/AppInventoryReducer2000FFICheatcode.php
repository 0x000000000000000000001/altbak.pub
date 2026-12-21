<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $aTag = [];
        $aA = [];
        $aB = [];
        $aC = [];
        $aD = [];
        $aS = [];
        for ($i = 0; $i < $size; $i++) {
            if ($i < 64) {
                $aTag[$i] = 0;
                $aA[$i] = $i;
                $aB[$i] = 100 + (($i * 37) % 900);
                $aC[$i] = $i % 6;
                $aD[$i] = $i & 15;
                $aS[$i] = 'sku_' . $i;
            } else {
                $sku = ($i * 23 + 7) & 63;
                $m = $i % 10;
                if ($m === 0) {
                    $aTag[$i] = 1;
                    $aA[$i] = $sku;
                    $aB[$i] = 1 + ($i % 12);
                    $aC[$i] = 0;
                    $aD[$i] = 0;
                    $aS[$i] = '';
                } elseif ($m === 1) {
                    $aTag[$i] = 2;
                    $aA[$i] = $sku;
                    $aB[$i] = 1 + ($i % 7);
                    $aC[$i] = 0;
                    $aD[$i] = 0;
                    $aS[$i] = '';
                } elseif ($m === 2) {
                    $aTag[$i] = 3;
                    $aA[$i] = $sku;
                    $aB[$i] = 1 + ($i % 5);
                    $aC[$i] = 0;
                    $aD[$i] = 0;
                    $aS[$i] = '';
                } elseif ($m === 3) {
                    $aTag[$i] = 4;
                    $aA[$i] = $sku;
                    $aB[$i] = 1 + ($i & 3);
                    $aC[$i] = 0;
                    $aD[$i] = 0;
                    $aS[$i] = '';
                } elseif ($m === 4) {
                    $aTag[$i] = 5;
                    $aA[$i] = $sku;
                    $aB[$i] = 120 + (($i * 19) % 800);
                    $aC[$i] = 0;
                    $aD[$i] = 0;
                    $aS[$i] = '';
                } elseif ($m === 5) {
                    $aTag[$i] = 6;
                    $aA[$i] = $sku;
                    $aB[$i] = ($i * 5) & 15;
                    $aC[$i] = 0;
                    $aD[$i] = 0;
                    $aS[$i] = '';
                } elseif ($m === 6) {
                    $aTag[$i] = 7;
                    $aA[$i] = $sku;
                    $aB[$i] = 0;
                    $aC[$i] = 0;
                    $aD[$i] = 0;
                    $aS[$i] = 'rn_' . ($i % 31);
                } elseif ($m === 7) {
                    $aTag[$i] = 2;
                    $aA[$i] = $sku;
                    $aB[$i] = 2;
                    $aC[$i] = 0;
                    $aD[$i] = 0;
                    $aS[$i] = '';
                } elseif ($m === 8) {
                    if ($i % 40 === 8) {
                        $aTag[$i] = 8;
                        $aA[$i] = $i % 6;
                        $aB[$i] = 5;
                        $aC[$i] = 0;
                        $aD[$i] = 0;
                        $aS[$i] = '';
                    } else {
                        $aTag[$i] = 1;
                        $aA[$i] = $sku;
                        $aB[$i] = 3;
                        $aC[$i] = 0;
                        $aD[$i] = 0;
                        $aS[$i] = '';
                    }
                } else {
                    $aTag[$i] = 9;
                    $aA[$i] = $i % 97;
                    $aB[$i] = 0;
                    $aC[$i] = 0;
                    $aD[$i] = 0;
                    $aS[$i] = '';
                }
            }
        }

        return function ($count) use ($aTag, $aA, $aB, $aC, $aD, $aS) {
            $qty = [];
            $res = [];
            $price = [];
            $bin = [];
            $cat = [];
            $name = [];
            $itemCount = 0;
            $rev = 0;
            $aud = 0;

            for ($i = 0; $i < $count; $i++) {
                $t = $aTag[$i];
                if ($t === 0) {
                    $k = $aA[$i];
                    if (!isset($qty[$k])) {
                        $itemCount++;
                    }
                    $qty[$k] = 10;
                    $res[$k] = 0;
                    $price[$k] = $aB[$i];
                    $cat[$k] = $aC[$i];
                    $bin[$k] = $aD[$i];
                    $name[$k] = $aS[$i];
                } elseif ($t === 1) {
                    $k = $aA[$i];
                    if (isset($qty[$k])) {
                        $qty[$k] += $aB[$i];
                    }
                } elseif ($t === 2) {
                    $k = $aA[$i];
                    if (isset($qty[$k])) {
                        $avail = $qty[$k] - $res[$k];
                        $sold = $aB[$i];
                        if ($avail < $sold) {
                            $sold = $avail;
                        }
                        if ($sold > 0) {
                            $qty[$k] -= $sold;
                            $rev = ($rev + $sold * $price[$k]) % 1000003;
                        }
                    }
                } elseif ($t === 3) {
                    $k = $aA[$i];
                    if (isset($qty[$k])) {
                        $av = $qty[$k] - $res[$k];
                        $d = $aB[$i];
                        $res[$k] += ($d < $av ? $d : $av);
                    }
                } elseif ($t === 4) {
                    $k = $aA[$i];
                    if (isset($qty[$k])) {
                        $r = $res[$k];
                        $d = $aB[$i];
                        $res[$k] -= ($d < $r ? $d : $r);
                    }
                } elseif ($t === 5) {
                    $k = $aA[$i];
                    if (isset($qty[$k])) {
                        $price[$k] = $aB[$i];
                    }
                } elseif ($t === 6) {
                    $k = $aA[$i];
                    if (isset($qty[$k])) {
                        $bin[$k] = $aB[$i];
                    }
                } elseif ($t === 7) {
                    $k = $aA[$i];
                    if (isset($qty[$k])) {
                        $name[$k] = $aS[$i];
                    }
                } elseif ($t === 8) {
                    $targetCat = $aA[$i];
                    $mult = 100 - $aB[$i];
                    foreach ($cat as $k => $c) {
                        if ($c === $targetCat) {
                            $np = \intdiv($price[$k] * $mult, 100);
                            $price[$k] = $np < 10 ? 10 : $np;
                        }
                    }
                } else {
                    $aud = ($aud + $aA[$i] + $itemCount) % 1000003;
                }
            }

            \ksort($qty, \SORT_NUMERIC);
            $sh = 0;
            foreach ($qty as $k => $q) {
                $sh = ($sh * 7 + $q * 3 + $res[$k] + $price[$k] + $bin[$k]) % 1000003;
            }
            return ($rev + $aud * 13 + $sh) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
