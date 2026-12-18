import contextlib
import importlib.util
import io
import os
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import MagicMock, patch

spec = importlib.util.spec_from_file_location(
    "check_npm_registry", Path(__file__).with_name("check-npm-registry.py")
)
check = importlib.util.module_from_spec(spec)
spec.loader.exec_module(check)

publisher = check.publisher


class WaitForRegistryTest(unittest.TestCase):
    def setUp(self):
        self.packages = publisher.render("v1.2.3")
        self.cache = Path(tempfile.mkdtemp())
        self.addCleanup(os.environ.pop, "npm_config_cache", None)

    def test_returns_when_every_package_answers(self):
        with patch.object(check, "is_published", return_value=True) as published:
            check.wait_for_registry(self.packages, "1.2.3", "npm", self.cache, 60)
        self.assertEqual(published.call_count, len(self.packages))

    def test_polls_every_package_not_only_the_root(self):
        # The v0.10.1 failure: the root package answered while the platform
        # packages still returned 404. A poll of the root alone would have
        # passed and the launcher run would have failed.
        with patch.object(check, "is_published", return_value=True) as published:
            check.wait_for_registry(self.packages, "1.2.3", "npm", self.cache, 60)
        names = {call.args[1] for call in published.call_args_list}
        self.assertEqual(names, set(self.packages))
        self.assertIn("what-to-run-linux-x64", names)

    def test_retries_until_the_packages_answer(self):
        answers = [False] * len(self.packages) + [True] * len(self.packages)
        with patch.object(check, "is_published", side_effect=answers) as published:
            slept = []
            check.wait_for_registry(
                self.packages, "1.2.3", "npm", self.cache, 60,
                clock=lambda: 0, sleep=slept.append,
            )
        self.assertEqual(published.call_count, 2 * len(self.packages))
        self.assertEqual(slept, [15])

    def test_each_round_reads_a_fresh_cache(self):
        # A cached 404 would hide the packages that appeared meanwhile, the
        # way a cached incomplete install hid them from the old npx retry.
        caches = []
        answers = iter([False] * len(self.packages) + [True] * len(self.packages))

        def fake_published(npm, name, version):
            caches.append(os.environ["npm_config_cache"])
            return next(answers)

        with patch.object(check, "is_published", side_effect=fake_published):
            check.wait_for_registry(
                self.packages, "1.2.3", "npm", self.cache, 60,
                clock=lambda: 0, sleep=lambda _: None,
            )
        first = caches[:len(self.packages)]
        second = caches[len(self.packages):]
        self.assertEqual(len(set(first)), 1)
        self.assertEqual(len(set(second)), 1)
        self.assertNotEqual(first[0], second[0])

    def test_fails_naming_the_missing_packages_when_the_budget_ends(self):
        ticks = iter([0, 0, 61])
        with patch.object(check, "is_published", return_value=False), \
                self.assertRaises(SystemExit) as raised:
            check.wait_for_registry(
                self.packages, "1.2.3", "npm", self.cache, 60,
                clock=lambda: next(ticks), sleep=lambda _: None,
            )
        message = str(raised.exception)
        self.assertIn("after 60 seconds", message)
        self.assertIn("what-to-run-linux-x64", message)
        self.assertIn(publisher.NAME, message)


class MainTest(unittest.TestCase):
    def setUp(self):
        self.addCleanup(os.environ.pop, "npm_config_cache", None)

    def run_main(self, launcher):
        """Run main with the registry and the launcher stubbed out."""
        with patch.object(sys, "argv", ["check", "--tag", "v1.2.3"]), \
                patch.object(check, "resolve", side_effect=lambda tool: f"/fake/{tool}"), \
                patch.object(check, "is_published", return_value=True) as published, \
                patch.object(check, "run_launcher", return_value=launcher) as run, \
                contextlib.redirect_stdout(io.StringIO()) as out:
            check.main()
        return out.getvalue(), published, run

    def test_runs_the_launcher_and_prints_its_version(self):
        launcher = MagicMock(returncode=0, stdout="wtr 1.2.3\n", stderr="")
        output, published, run = self.run_main(launcher)
        self.assertEqual(run.call_count, 1)
        self.assertIn("wtr 1.2.3", output)
        names = {call.args[1] for call in published.call_args_list}
        self.assertEqual(names, set(publisher.render("v1.2.3")))

    def test_fails_when_the_launcher_prints_another_version(self):
        launcher = MagicMock(returncode=0, stdout="wtr 9.9.9\n", stderr="")
        with self.assertRaises(SystemExit) as raised:
            self.run_main(launcher)
        message = str(raised.exception)
        self.assertIn("did not print 'wtr 1.2.3'", message)
        self.assertIn("wtr 9.9.9", message)

    def test_fails_with_the_launcher_transcript_when_it_fails(self):
        launcher = MagicMock(returncode=1, stdout="", stderr="boom\n")
        with self.assertRaises(SystemExit) as raised:
            self.run_main(launcher)
        self.assertIn("boom", str(raised.exception))


class ResolveTest(unittest.TestCase):
    def test_fails_naming_the_missing_tool(self):
        with patch.object(check.shutil, "which", return_value=None), \
                self.assertRaises(SystemExit) as raised:
            check.resolve("npm")
        self.assertIn("npm", str(raised.exception))


if __name__ == "__main__":
    unittest.main()
