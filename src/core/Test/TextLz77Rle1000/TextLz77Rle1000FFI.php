<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $matchLen = function ($input, $p1, $p2, $n) {
            $acc = 0;
            while ($acc < 18 && $p2 + $acc < $n && $input[$p1 + $acc] === $input[$p2 + $acc]) {
                $acc++;
            }
            return $acc;
        };

        $compress = function ($input) use ($matchLen) {
            $n = \count($input);
            $out = [];
            $pos = 0;
            while ($pos < $n) {
                $winStart = $pos > 64 ? $pos - 64 : 0;
                $bestDist = 0;
                $bestLen = 0;
                for ($cur = $winStart; $cur < $pos; $cur++) {
                    $l = $matchLen($input, $cur, $pos, $n);
                    if ($l > $bestLen) {
                        $bestDist = $pos - $cur;
                        $bestLen = $l;
                    }
                }
                if ($bestLen >= 3) {
                    $out[] = (object)['tag' => 1, 'dist' => $bestDist, 'len' => $bestLen];
                    $pos += $bestLen;
                } else {
                    $out[] = (object)['tag' => 0, 'b' => $input[$pos]];
                    $pos++;
                }
            }
            return $out;
        };

        $decompress = function ($tokens) {
            $out = [];
            foreach ($tokens as $tok) {
                if ($tok->tag === 0) {
                    $out[] = $tok->b;
                } else {
                    $dist = $tok->dist;
                    $ln = $tok->len;
                    for ($k = 0; $k < $ln; $k++) {
                        $out[] = $out[\count($out) - $dist];
                    }
                }
            }
            return $out;
        };

        $checksum = function ($xs) {
            return \array_reduce($xs, function ($acc, $x) {
                return ($acc * 31 + $x) % 1000003;
            }, 0);
        };

        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $blk = $i % 32;
            $input[] = $blk < 16 ? (65 + ($blk % 6)) : (65 + (($i * 7 + $blk) % 12));
        }

        return function ($count) use ($input, $compress, $decompress, $checksum) {
            $slice = ($count === \count($input)) ? $input : \array_slice($input, 0, $count);
            $toks = $compress($slice);
            $rt = $decompress($toks);
            return (\count($toks) * 17 + $checksum($rt)) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
