<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $findChar = function ($s, $ch, $i, $n) {
            while ($i < $n) {
                if ($s[$i] === $ch) {
                    return $i;
                }
                $i++;
            }
            return $n;
        };

        $parseInlines = function ($s) use ($findChar) {
            $n = \strlen($s);
            $acc = [];
            $buf = '';
            $i = 0;
            while ($i < $n) {
                $c = $s[$i];
                if ($c === '`') {
                    $end = $findChar($s, '`', $i + 1, $n);
                    if ($buf !== '') {
                        $acc[] = (object)['tag' => 0, 's' => $buf];
                        $buf = '';
                    }
                    $acc[] = (object)['tag' => 1, 's' => \substr($s, $i + 1, $end - $i - 1)];
                    $i = $end + 1;
                } elseif ($c === '*' && $i + 1 < $n && $s[$i + 1] === '*') {
                    $end = $findChar($s, '*', $i + 2, $n);
                    if ($buf !== '') {
                        $acc[] = (object)['tag' => 0, 's' => $buf];
                        $buf = '';
                    }
                    $acc[] = (object)['tag' => 2, 's' => \substr($s, $i + 2, $end - $i - 2)];
                    $i = $end + 2;
                } else {
                    $buf .= $c;
                    $i++;
                }
            }
            if ($buf !== '') {
                $acc[] = (object)['tag' => 0, 's' => $buf];
            }
            return $acc;
        };

        $parseLine = function ($line) use ($parseInlines) {
            $len = \strlen($line);
            if ($len >= 3 && \substr($line, 0, 3) === '###') {
                return (object)['tag' => 0, 'lvl' => 3, 'xs' => $parseInlines($len > 4 ? \substr($line, 4) : '')];
            }
            if ($len >= 2 && \substr($line, 0, 2) === '##') {
                return (object)['tag' => 0, 'lvl' => 2, 'xs' => $parseInlines($len > 3 ? \substr($line, 3) : '')];
            }
            if ($len >= 1 && $line[0] === '#') {
                return (object)['tag' => 0, 'lvl' => 1, 'xs' => $parseInlines($len > 2 ? \substr($line, 2) : '')];
            }
            if ($len >= 2 && \substr($line, 0, 2) === '- ') {
                return (object)['tag' => 1, 'xs' => $parseInlines(\substr($line, 2))];
            }
            return (object)['tag' => 2, 'xs' => $parseInlines($line)];
        };

        $renderInline = function ($in) {
            if ($in->tag === 0) {
                return $in->s;
            }
            if ($in->tag === 1) {
                return '<code>' . $in->s . '</code>';
            }
            return '<strong>' . $in->s . '</strong>';
        };

        $renderBlock = function ($b) use ($renderInline) {
            $inner = \implode('', \array_map($renderInline, $b->xs));
            if ($b->tag === 0) {
                $tag = 'h' . $b->lvl;
                return '<' . $tag . '>' . $inner . '</' . $tag . '>';
            }
            if ($b->tag === 1) {
                return '<li>' . $inner . '</li>';
            }
            return '<p>' . $inner . '</p>';
        };

        $hashStr = function ($s) {
            $n = \strlen($s);
            $acc = 0;
            for ($i = 0; $i < $n; $i++) {
                $acc = ($acc * 31 + \ord($s[$i])) % 1000003;
            }
            return $acc;
        };

        $lines = [];
        for ($i = 0; $i < $size; $i++) {
            $m = $i % 5;
            if ($m === 0) {
                $lines[] = '# Section ' . $i . ' with `code_' . $i . '`';
            } elseif ($m === 1) {
                $lines[] = '## Sub **bold' . $i . '** item';
            } elseif ($m === 2) {
                $lines[] = '- bullet `k' . $i . '` and **val' . $i . '**';
            } elseif ($m === 3) {
                $lines[] = '### Note ' . $i;
            } else {
                $lines[] = 'Plain text line ' . $i . ' with `inline` and **emphasis** end.';
            }
        }
        $doc = \implode("\n", $lines);

        return function ($_count) use ($doc, $parseLine, $renderBlock, $hashStr) {
            $srcLines = \explode("\n", $doc);
            $rendered = \array_map(function ($line) use ($parseLine, $renderBlock) {
                return $renderBlock($parseLine($line));
            }, $srcLines);
            $html = \implode("\n", $rendered);
            return (\strlen($html) * 13 + $hashStr($html)) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
