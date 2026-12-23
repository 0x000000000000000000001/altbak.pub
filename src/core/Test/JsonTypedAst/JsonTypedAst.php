<?php

$drive = function ($parse, $decode, $decodeText, $encode, $fingerprint) {
    return function () use ($parse, $decode, $decodeText, $encode, $fingerprint) {
        $canonical = null;
        $canonical = function ($value) use (&$canonical) {
            if (\is_array($value)) {
                $out = [];
                foreach ($value as $item) {
                    $out[] = $canonical($item);
                }
                return $out;
            }
            if ($value instanceof \stdClass) {
                $arr = (array) $value;
                \ksort($arr, SORT_STRING);
                $obj = new \stdClass();
                foreach ($arr as $k => $v) {
                    $obj->$k = $canonical($v);
                }
                return $obj;
            }
            return $value;
        };
        $hashJson = function ($value) use ($canonical) {
            $json = \json_encode($canonical($value), JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
            $json = \str_replace(
                ['<', '>', '&', "\xe2\x80\xa8", "\xe2\x80\xa9"],
                ['\\u003c', '\\u003e', '\\u0026', '\\u2028', '\\u2029'],
                $json
            );
            return \hash('sha256', $json);
        };

        $corpusPath = \getenv('DIAG_CORPUS');
        if ($corpusPath === false || $corpusPath === '') {
            throw new \RuntimeException('DIAG_CORPUS environment variable is required');
        }
        $files = \json_decode(\file_get_contents($corpusPath));
        $texts = [];
        foreach ($files as $file) {
            $texts[] = $file->contents;
        }
        $n = \count($texts);

        $parsed = [];
        $expectedJSON = [];
        $expectedAST = [];
        for ($i = 0; $i < $n; $i++) {
            $p = $parse($texts[$i]);
            $parsed[] = $p;
            $expectedJSON[] = $hashJson(\json_decode($texts[$i]));
            $expectedAST[] = $hashJson(\json_decode($fingerprint($decode($p))));
        }

        $sink = null;
        $phases = [];
        foreach (['parse', 'decode', 'combined'] as $phase) {
            $samples = [];
            for ($pass = 0; $pass < 7; $pass++) {
                $results = [];
                $start = \hrtime(true);
                for ($i = 0; $i < $n; $i++) {
                    if ($phase === 'parse') {
                        $result = $parse($texts[$i]);
                    } elseif ($phase === 'decode') {
                        $result = $decode($parsed[$i]);
                    } else {
                        $result = $decodeText($texts[$i]);
                    }
                    $results[$i] = $result;
                    $sink = $result;
                }
                $elapsedUs = (\hrtime(true) - $start) / 1000.0;
                $fps = [];
                for ($i = 0; $i < $n; $i++) {
                    $encoded = $phase === 'parse' ? $encode($results[$i]) : $fingerprint($results[$i]);
                    $fps[] = $hashJson(\json_decode($encoded));
                }
                $exp = $phase === 'parse' ? $expectedJSON : $expectedAST;
                if ($fps !== $exp) {
                    throw new \RuntimeException('Unstable ' . $phase . ' output');
                }
                unset($results);
                if ($pass >= 2) {
                    $samples[] = ['time_us' => $elapsedUs];
                }
            }
            $minTime = $samples[0]['time_us'];
            foreach ($samples as $s) {
                if ($s['time_us'] < $minTime) {
                    $minTime = $s['time_us'];
                }
            }
            $phases[$phase] = ['samples' => $samples, 'time_us' => $minTime];
        }
        $GLOBALS['polypurs_json_sink'] = $sink;
        echo \json_encode([
            'backend' => 'php',
            'modules' => $n,
            'fingerprints' => $expectedAST,
            'json_fingerprints' => $expectedJSON,
            'phases' => $phases,
            'php' => PHP_VERSION,
        ]) . "\n";
        return null;
    };
};

$exports['drive'] = $drive;
return $exports;
