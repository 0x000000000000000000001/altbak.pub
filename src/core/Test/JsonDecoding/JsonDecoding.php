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
        $names = [];
        $indices = [];
        foreach ($files as $i => $file) {
            $texts[] = $file->contents;
            $names[] = $file->name;
            if (!empty($file->benchmark)) {
                $indices[] = $i;
            }
        }
        if (\count($indices) === 0) {
            throw new \RuntimeException('No timed cases');
        }

        $parsed = [];
        $expectedJSON = [];
        $expectedAST = [];
        foreach ($texts as $i => $text) {
            $p = $parse($text);
            $parsed[] = $p;
            $expectedJSON[] = $hashJson(\json_decode($text));
            $expectedAST[] = $hashJson(\json_decode($fingerprint($decode($p))));
        }

        $sink = null;
        $phases = [];
        foreach (['parse', 'decode', 'combined'] as $phase) {
            $samples = [];
            for ($pass = 0; $pass < 7; $pass++) {
                $results = [];
                $start = \hrtime(true);
                foreach ($indices as $slot => $i) {
                    if ($phase === 'parse') {
                        $result = $parse($texts[$i]);
                    } elseif ($phase === 'decode') {
                        $result = $decode($parsed[$i]);
                    } else {
                        $result = $decodeText($texts[$i]);
                    }
                    $results[$slot] = $result;
                    $sink = $result;
                }
                $elapsedUs = (\hrtime(true) - $start) / 1000.0;
                $fps = [];
                $exp = [];
                foreach ($indices as $slot => $i) {
                    $encoded = $phase === 'parse' ? $encode($results[$slot]) : $fingerprint($results[$slot]);
                    $fps[] = $hashJson(\json_decode($encoded));
                    $exp[] = $phase === 'parse' ? $expectedJSON[$i] : $expectedAST[$i];
                }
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
            'modules' => \count($files),
            'timed_cases' => \count($indices),
            'names' => $names,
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
