provider "aws" {
  region = "us-west-2"
}

variable "ami_id" {
  default = "ami-0abcdef1234567890"
}

resource "aws_instance" "example" {
  ami           = "${var.ami_id}"
  instance_type = "t2.micro"

  tags {
    Name = "example-instance"
  }

  key_name = "{noncurrent_days = 3, noncurrent_expiration = 2}"
}

output "instance_id" {
  value = "${aws_instance.example.id}"
}