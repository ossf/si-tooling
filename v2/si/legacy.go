package si

// UnmarshalYAML accepts security-policy, the name Security Insights used for
// vulnerability-reporting.policy before v2.2.0. Its value lands in Policy, and
// policy wins when a file sets both.
func (v *VulnerabilityReporting) UnmarshalYAML(unmarshal func(any) error) error {
	type plain VulnerabilityReporting // no methods, so decoding it does not recurse
	aux := struct {
		Plain          plain `yaml:",inline"`
		SecurityPolicy *URL  `yaml:"security-policy"`
	}{}
	if err := unmarshal(&aux); err != nil {
		return err
	}
	*v = VulnerabilityReporting(aux.Plain)
	if v.Policy == nil {
		v.Policy = aux.SecurityPolicy
	}
	return nil
}
