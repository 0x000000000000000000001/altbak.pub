<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $escapeStr = function ($s) {
            $n = \strlen($s);
            $out = '"';
            for ($i = 0; $i < $n; $i++) {
                $c = $s[$i];
                if ($c === '"') {
                    $out .= '\\"';
                } elseif ($c === '\\') {
                    $out .= '\\\\';
                } elseif ($c === "\n") {
                    $out .= '\\n';
                } else {
                    $out .= $c;
                }
            }
            return $out . '"';
        };

        $printJson = null;
        $printJson = function ($j) use (&$printJson, $escapeStr) {
            $tag = $j->tag;
            if ($tag === 0) {
                return 'null';
            }
            if ($tag === 1) {
                return $j->b ? 'true' : 'false';
            }
            if ($tag === 2) {
                return (string)$j->n;
            }
            if ($tag === 3) {
                return $escapeStr($j->s);
            }
            if ($tag === 4) {
                $parts = \array_map($printJson, $j->xs);
                return '[' . \implode(',', $parts) . ']';
            }
            $parts = \array_map(function ($kv) use ($escapeStr, $printJson) {
                return $escapeStr($kv[0]) . ':' . $printJson($kv[1]);
            }, $j->kvs);
            return '{' . \implode(',', $parts) . '}';
        };

        $mkItem = function ($i) {
            $name = 'item_' . $i . (($i % 7 === 0) ? '\\"ok' : '');
            $third = ($i % 4 === 0)
                ? (object)['tag' => 0]
                : (object)['tag' => 3, 's' => 'std'];
            return (object)[
                'tag' => 5,
                'kvs' => [
                    ['id', (object)['tag' => 2, 'n' => $i]],
                    ['name', (object)['tag' => 3, 's' => $name]],
                    ['active', (object)['tag' => 1, 'b' => ($i % 2 === 0)]],
                    ['tags', (object)[
                        'tag' => 4,
                        'xs' => [
                            (object)['tag' => 2, 'n' => $i % 5],
                            (object)['tag' => 2, 'n' => ($i * 3) % 11],
                            $third,
                        ],
                    ]],
                ],
            ];
        };

        $hashStr = function ($s) {
            $n = \strlen($s);
            $acc = 0;
            for ($i = 0; $i < $n; $i++) {
                $acc = ($acc * 31 + \ord($s[$i])) % 1000003;
            }
            return $acc;
        };

        $items = [];
        for ($i = 0; $i < $size; $i++) {
            $items[] = $mkItem($i);
        }
        $doc = (object)['tag' => 4, 'xs' => $items];

        return function ($count) use ($doc, $items, $printJson, $hashStr) {
            $d = ($count === \count($items))
                ? $doc
                : (object)['tag' => 4, 'xs' => \array_slice($items, 0, $count)];
            $out = $printJson($d);
            return (\strlen($out) * 17 + $hashStr($out)) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
