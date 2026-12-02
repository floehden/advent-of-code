



if __name__ == "__main__":
    with open("input.txt", "r") as f:
        input = [line for line in f]
    output:list = []
    for line in input:
        output.append(line)

    print(output)

    ret: int = 0
    for num in output:
        ret+=int(num)

    with open("output.txt", "w") as outfile:
        outfile.write(str(ret))
