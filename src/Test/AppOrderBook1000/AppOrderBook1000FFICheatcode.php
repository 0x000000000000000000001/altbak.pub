<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $oIsBuy = [];
        $oPrice = [];
        $oQty = [];
        for ($i = 0; $i < $size; $i++) {
            $oIsBuy[$i] = (($i & 1) === 0);
            $oPrice[$i] = 95 + (($i * 17 + 3) % 20);
            $oQty[$i] = 1 + (($i * 7 + 2) % 15);
        }

        return function ($count) use ($oIsBuy, $oPrice, $oQty) {
            // bidPrices kept sorted ascending (best bid at index bidN - 1)
            // askPrices kept sorted descending (best ask at index askN - 1)
            $bidPrices = [];
            $bidN = 0;
            $bidQ = [];
            $bidH = [];
            $bidT = [];

            $askPrices = [];
            $askN = 0;
            $askQ = [];
            $askH = [];
            $askT = [];

            $vol = 0;
            $turn = 0;

            for ($i = 0; $i < $count; $i++) {
                $price = $oPrice[$i];
                $rem = $oQty[$i];
                if ($oIsBuy[$i]) {
                    while ($rem > 0 && $askN > 0) {
                        $ap = $askPrices[$askN - 1];
                        if ($ap > $price) {
                            break;
                        }
                        $filled = 0;
                        $h = $askH[$ap];
                        $t = $askT[$ap];
                        while ($rem > 0 && $h < $t) {
                            $q = $askQ[$ap][$h];
                            if ($q <= $rem) {
                                $rem -= $q;
                                $filled += $q;
                                $h++;
                            } else {
                                $askQ[$ap][$h] = $q - $rem;
                                $filled += $rem;
                                $rem = 0;
                            }
                        }
                        if ($h >= $t) {
                            unset($askQ[$ap], $askH[$ap], $askT[$ap]);
                            $askN--;
                        } else {
                            $askH[$ap] = $h;
                        }
                        $vol = ($vol + $filled) % 1000003;
                        $turn = ($turn + $filled * $ap) % 1000003;
                    }
                    if ($rem > 0) {
                        if (isset($bidQ[$price])) {
                            $bidQ[$price][$bidT[$price]++] = $rem;
                        } else {
                            $bidQ[$price] = [$rem];
                            $bidH[$price] = 0;
                            $bidT[$price] = 1;
                            // Insert $price into ascending $bidPrices[0..$bidN-1]
                            $j = $bidN - 1;
                            while ($j >= 0 && $bidPrices[$j] > $price) {
                                $bidPrices[$j + 1] = $bidPrices[$j];
                                $j--;
                            }
                            $bidPrices[$j + 1] = $price;
                            $bidN++;
                        }
                    }
                } else {
                    while ($rem > 0 && $bidN > 0) {
                        $bp = $bidPrices[$bidN - 1];
                        if ($bp < $price) {
                            break;
                        }
                        $filled = 0;
                        $h = $bidH[$bp];
                        $t = $bidT[$bp];
                        while ($rem > 0 && $h < $t) {
                            $q = $bidQ[$bp][$h];
                            if ($q <= $rem) {
                                $rem -= $q;
                                $filled += $q;
                                $h++;
                            } else {
                                $bidQ[$bp][$h] = $q - $rem;
                                $filled += $rem;
                                $rem = 0;
                            }
                        }
                        if ($h >= $t) {
                            unset($bidQ[$bp], $bidH[$bp], $bidT[$bp]);
                            $bidN--;
                        } else {
                            $bidH[$bp] = $h;
                        }
                        $vol = ($vol + $filled) % 1000003;
                        $turn = ($turn + $filled * $bp) % 1000003;
                    }
                    if ($rem > 0) {
                        if (isset($askQ[$price])) {
                            $askQ[$price][$askT[$price]++] = $rem;
                        } else {
                            $askQ[$price] = [$rem];
                            $askH[$price] = 0;
                            $askT[$price] = 1;
                            // Insert $price into descending $askPrices[0..$askN-1]
                            $j = $askN - 1;
                            while ($j >= 0 && $askPrices[$j] < $price) {
                                $askPrices[$j + 1] = $askPrices[$j];
                                $j--;
                            }
                            $askPrices[$j + 1] = $price;
                            $askN++;
                        }
                    }
                }
            }

            $bc = 0;
            for ($k = 0; $k < $bidN; $k++) {
                $p = $bidPrices[$k];
                $bc += $bidT[$p] - $bidH[$p];
            }
            $ac = 0;
            for ($k = 0; $k < $askN; $k++) {
                $p = $askPrices[$k];
                $ac += $askT[$p] - $askH[$p];
            }
            return ($turn + $vol * 7 + $bc * 13 + $ac * 19) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
