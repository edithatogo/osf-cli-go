"""Synthetic negative cases for the pre-publication identity boundary."""
import copy
import unittest

from container_release import IMAGE, validate_descriptor, validate_targets


class ContainerReleaseIdentityTests(unittest.TestCase):
    def setUp(self):
        self.descriptor = {"name": "io.github.edithatogo/osf-cli-go", "version": "1.2.3",
                           "packages": [{"registryType": "oci", "identifier": IMAGE + ":1.2.3",
                                         "transport": {"type": "stdio"}}]}
        self.source = "a" * 40

    def test_matching_tag_is_accepted(self):
        receipt = validate_descriptor(self.descriptor, "refs/tags/v1.2.3", self.source)
        self.assertEqual(receipt["version_tag"], IMAGE + ":1.2.3")

    def test_branch_and_wrong_tag_are_rejected(self):
        for ref in ["refs/heads/master", "refs/tags/v1.2.4", "refs/tags/1.2.3"]:
            with self.subTest(ref=ref), self.assertRaises(ValueError):
                validate_descriptor(self.descriptor, ref, self.source)

    def test_wrong_source_is_rejected(self):
        for source in ["master", "a" * 39, "g" * 40]:
            with self.subTest(source=source), self.assertRaises(ValueError):
                validate_descriptor(self.descriptor, "refs/tags/v1.2.3", source)

    def test_descriptor_identity_cannot_drift(self):
        changes = [
            lambda d: d.update(name="unreviewed/server"),
            lambda d: d.update(version="1.2.3\nother"),
            lambda d: d.update(version="1.2.3+build"),
            lambda d: d.update(packages=[]),
            lambda d: d["packages"].append(copy.deepcopy(d["packages"][0])),
            lambda d: d["packages"][0].update(identifier="ghcr.io/other/server:1.2.3"),
            lambda d: d["packages"][0].update(registryType="npm"),
            lambda d: d["packages"][0].update(transport={"type": "streamable-http"}),
        ]
        for change in changes:
            descriptor = copy.deepcopy(self.descriptor)
            change(descriptor)
            with self.subTest(descriptor=descriptor), self.assertRaises(ValueError):
                validate_descriptor(descriptor, "refs/tags/v1.2.3", self.source)

    def test_prerelease_version_is_read_from_descriptor(self):
        self.descriptor["version"] = "2.0.0-rc.1"
        self.descriptor["packages"][0]["identifier"] = IMAGE + ":2.0.0-rc.1"
        receipt = validate_descriptor(self.descriptor, "refs/tags/v2.0.0-rc.1", self.source)
        self.assertEqual(receipt["version"], "2.0.0-rc.1")

    def test_version_and_optional_latest_are_accepted(self):
        version = IMAGE + ":1.2.3"
        self.assertEqual(validate_targets("1.2.3", version), [version])
        self.assertEqual(validate_targets("1.2.3", version + "\n" + IMAGE + ":latest\n"),
                         [version, IMAGE + ":latest"])

    def test_missing_duplicate_or_unreviewed_targets_are_rejected(self):
        version = IMAGE + ":1.2.3"
        for targets in ["", IMAGE + ":latest", version + "\n" + version,
                        version + "\n" + IMAGE + ":master",
                        version + "\n" + "ghcr.io/other/server:1.2.3",
                        " " + version]:
            with self.subTest(targets=targets), self.assertRaises(ValueError):
                validate_targets("1.2.3", targets)

    def test_prerelease_cannot_move_latest(self):
        version = "2.0.0-rc.1"
        with self.assertRaises(ValueError):
            validate_targets(version, IMAGE + ":" + version + "\n" + IMAGE + ":latest")


if __name__ == "__main__":
    unittest.main()
