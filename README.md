# hakawshostnames
Generate a list of all AWS hostnames

## Usage

```
hakawshostnames
hakawshostnames -region us-east-1
hakawshostnames -region us-east-1,eu-west-1
```

By default, hostnames for every IPv4 prefix in AWS `ip-ranges.json` are printed to stdout.

### Flags

- `-region`: comma-separated list of AWS regions to include. When omitted, all regions are included.
