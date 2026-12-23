<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $cats = ['books', 'food', 'tech', 'home', 'music', 'games', 'tools', 'sport'];
        $lines = [];
        for ($i = 0; $i < $size; $i++) {
            $qty = 1 + (($i * 3) % 9);
            $price = 100 + (($i * 47 + 19) % 900);
            $note = ($i % 5 === 0) ? ('"item, ' . $i . '"') : ('item_' . $i);
            $lines[$i] = $i . ',' . $cats[$i % 8] . ',' . $qty . ',' . $price . ',' . $note;
        }
        $csv = \implode("\n", $lines);

        return function ($_count) use ($csv) {
            $cnt = [];
            $tot = [];
            $mx = [];
            $p = 0;
            $slen = \strlen($csv);
            while ($p < $slen) {
                // Field 0: id
                $c0 = \strpos($csv, ',', $p);
                $nl = \strpos($csv, "\n", $p);
                if ($nl === false) {
                    $nl = $slen;
                }
                if ($c0 === false || $c0 > $nl) {
                    $p = $nl + 1;
                    continue;
                }
                $p = $c0 + 1;

                // Field 1: cat
                $c1 = \strpos($csv, ',', $p);
                if ($c1 === false || $c1 > $nl) {
                    $c1 = $nl;
                }
                $cat = \substr($csv, $p, $c1 - $p);
                $p = ($c1 < $nl) ? ($c1 + 1) : $nl;

                // Field 2: qty
                $qty = 0;
                while ($p < $nl) {
                    $d = \ord($csv[$p]) - 48;
                    if ($d < 0 || $d > 9) {
                        break;
                    }
                    $qty = $qty * 10 + $d;
                    $p++;
                }
                while ($p < $nl && $csv[$p] !== ',') {
                    $p++;
                }
                if ($p < $nl) {
                    $p++;
                }

                // Field 3: price
                $price = 0;
                while ($p < $nl) {
                    $d = \ord($csv[$p]) - 48;
                    if ($d < 0 || $d > 9) {
                        break;
                    }
                    $price = $price * 10 + $d;
                    $p++;
                }
                $p = $nl + 1;

                if ($cat === '') {
                    continue;
                }
                $amt = $qty * $price;
                if (isset($cnt[$cat])) {
                    $cnt[$cat]++;
                    $tot[$cat] += $amt;
                    if ($amt > $mx[$cat]) {
                        $mx[$cat] = $amt;
                    }
                } else {
                    $cnt[$cat] = 1;
                    $tot[$cat] = $amt;
                    $mx[$cat] = $amt;
                }
            }

            \ksort($cnt, \SORT_STRING);
            $acc = 0;
            foreach ($cnt as $cat => $c) {
                $acc = ($acc * 31 + $c * 7 + $tot[$cat] + $mx[$cat]) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
