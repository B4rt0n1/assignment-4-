provider "aws" {
  region = var.aws_region
}

# Get the default VPC of the account
data "aws_vpc" "default" {
  default = true
}

resource "aws_security_group" "app_sg" {
  name        = "microservices_sg"
  description = "Allow inbound traffic"
  vpc_id      = data.aws_vpc.default.id   # <-- force default VPC

  ingress {
    from_port   = 80
    to_port     = 80
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
  ingress {
    from_port   = 3000
    to_port     = 3000
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
  ingress {
    from_port   = 9090
    to_port     = 9090
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
  ingress {
    from_port   = 22
    to_port     = 22
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_instance" "app" {
  ami                    = var.ami_id
  instance_type          = var.instance_type
  key_name               = var.key_name
  vpc_security_group_ids = [aws_security_group.app_sg.id]

  # The instance will automatically launch in the default VPC (default subnet),
  # but we can optionally specify the subnet from the default VPC.
  # Adding subnet_id ensures the instance is placed correctly.
  subnet_id = data.aws_subnet.default.id   # explained below

  user_data = <<-EOF
    #!/bin/bash
    yum update -y
    amazon-linux-extras install docker -y
    service docker start
    usermod -a -G docker ec2-user
    curl -L "https://github.com/docker/compose/releases/download/v2.20.2/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
    chmod +x /usr/local/bin/docker-compose
    # Clone your repo (replace with actual URL)
    git clone https://your-repo/assignment-4-5-golang.git /home/ec2-user/app
    cd /home/ec2-user/app
    docker-compose up -d
  EOF

  tags = {
    Name = "microservices-instance"
  }
}

# Data source to get one of the default subnets in the default VPC
data "aws_subnet" "default" {
  vpc_id            = data.aws_vpc.default.id
  default_for_az    = false   # we just need any subnet; better to filter by availability zones if needed
  availability_zone = "${var.aws_region}a"   # use the first AZ of the region
}