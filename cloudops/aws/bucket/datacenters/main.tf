provider "aws" {
  region = "us-west-2"
}

variable "ami_id" {
  default = "ami-0abcdef1234567890"
}

resource "aws_s3_bucket" "other_bucket" {
  ami           = "${var.ami_id}"
  instance_type = "t2.micro"

  tags {
    Name = "example-instance"
  }
}

output "instance_id" {
  value = "${aws_instance.example.id}"
}