<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $lines = [];
        for ($i = 0; $i < $size; $i++) {
            $m = $i % 5;
            if ($m === 0) {
                $lines[$i] = '# Section ' . $i . ' with `code_' . $i . '`';
            } elseif ($m === 1) {
                $lines[$i] = '## Sub **bold' . $i . '** item';
            } elseif ($m === 2) {
                $lines[$i] = '- bullet `k' . $i . '` and **val' . $i . '**';
            } elseif ($m === 3) {
                $lines[$i] = '### Note ' . $i;
            } else {
                $lines[$i] = 'Plain text line ' . $i . ' with `inline` and **emphasis** end.';
            }
        }
        $doc = \implode("\n", $lines);

        return function ($_count) use ($doc) {
            $out = '';
            $p = 0;
            $dlen = \strlen($doc);
            $first = true;
            while ($p < $dlen) {
                $nl = \strpos($doc, "\n", $p);
                if ($nl === false) {
                    $nl = $dlen;
                }
                if (!$first) {
                    $out .= "\n";
                }
                $first = false;
                $llen = $nl - $p;
                $close = '</p>';
                $start = $p;
                if ($llen >= 3 && $doc[$p] === '#' && $doc[$p + 1] === '#' && $doc[$p + 2] === '#') {
                    $out .= '<h3>';
                    $close = '</h3>';
                    $start = $p + 4;
                } elseif ($llen >= 2 && $doc[$p] === '#' && $doc[$p + 1] === '#') {
                    $out .= '<h2>';
                    $close = '</h2>';
                    $start = $p + 3;
                } elseif ($llen >= 1 && $doc[$p] === '#') {
                    $out .= '<h1>';
                    $close = '</h1>';
                    $start = $p + 2;
                } elseif ($llen >= 2 && $doc[$p] === '-' && $doc[$p + 1] === ' ') {
                    $out .= '<li>';
                    $close = '</li>';
                    $start = $p + 2;
                } else {
                    $out .= '<p>';
                }

                $i = $start;
                while ($i < $nl) {
                    $c = $doc[$i];
                    if ($c === '`') {
                        $e = \strpos($doc, '`', $i + 1);
                        if ($e === false || $e > $nl) {
                            $e = $nl;
                        }
                        $out .= '<code>' . \substr($doc, $i + 1, $e - $i - 1) . '</code>';
                        $i = $e + 1;
                    } elseif ($c === '*' && $i + 1 < $nl && $doc[$i + 1] === '*') {
                        $e = \strpos($doc, '*', $i + 2);
                        if ($e === false || $e > $nl) {
                            $e = $nl;
                        }
                        $out .= '<strong>' . \substr($doc, $i + 2, $e - $i - 2) . '</strong>';
                        $i = $e + 2;
                    } else {
                        $span = \strcspn($doc, '`*', $i, $nl - $i);
                        if ($span > 0) {
                            $out .= \substr($doc, $i, $span);
                            $i += $span;
                        } else {
                            $out .= $c;
                            $i++;
                        }
                    }
                }
                $out .= $close;
                $p = $nl + 1;
            }

            $olen = \strlen($out);
            $h = 0;
            for ($i = 0; $i < $olen; $i++) {
                $h = ($h * 31 + \ord($out[$i])) % 1000003;
            }
            return ($olen * 13 + $h) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
