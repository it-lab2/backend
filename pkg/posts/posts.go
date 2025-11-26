// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package posts

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// PostsMetaData contains all meta data concerning the Posts contract.
var PostsMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"int64\",\"name\":\"_userID\",\"type\":\"int64\"},{\"internalType\":\"bytes32\",\"name\":\"_postHash\",\"type\":\"bytes32\"}],\"name\":\"createPost\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int64\",\"name\":\"_userID\",\"type\":\"int64\"}],\"name\":\"getPosts\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int64\",\"name\":\"\",\"type\":\"int64\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"posts\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x6080604052348015600e575f5ffd5b5061040f8061001c5f395ff3fe608060405234801561000f575f5ffd5b506004361061003f575f3560e01c80635b4421da146100435780638f4fea57146100735780639150bb551461008f575b5f5ffd5b61005d60048036038101906100589190610200565b6100bf565b60405161006a9190610256565b60405180910390f35b61008d60048036038101906100889190610299565b6100e9565b005b6100a960048036038101906100a491906102d7565b610127565b6040516100b691906103b9565b60405180910390f35b5f602052815f5260405f2081815481106100d7575f80fd5b905f5260205f20015f91509150505481565b5f5f8360070b60070b81526020019081526020015f2081908060018154018082558091505060019003905f5260205f20015f90919091909150555050565b60605f5f8360070b60070b81526020019081526020015f2080548060200260200160405190810160405280929190818152602001828054801561018757602002820191905f5260205f20905b815481526020019060010190808311610173575b50505050509050919050565b5f5ffd5b5f8160070b9050919050565b6101ac81610197565b81146101b6575f5ffd5b50565b5f813590506101c7816101a3565b92915050565b5f819050919050565b6101df816101cd565b81146101e9575f5ffd5b50565b5f813590506101fa816101d6565b92915050565b5f5f6040838503121561021657610215610193565b5b5f610223858286016101b9565b9250506020610234858286016101ec565b9150509250929050565b5f819050919050565b6102508161023e565b82525050565b5f6020820190506102695f830184610247565b92915050565b6102788161023e565b8114610282575f5ffd5b50565b5f813590506102938161026f565b92915050565b5f5f604083850312156102af576102ae610193565b5b5f6102bc858286016101b9565b92505060206102cd85828601610285565b9150509250929050565b5f602082840312156102ec576102eb610193565b5b5f6102f9848285016101b9565b91505092915050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b6103348161023e565b82525050565b5f610345838361032b565b60208301905092915050565b5f602082019050919050565b5f61036782610302565b610371818561030c565b935061037c8361031c565b805f5b838110156103ac578151610393888261033a565b975061039e83610351565b92505060018101905061037f565b5085935050505092915050565b5f6020820190508181035f8301526103d1818461035d565b90509291505056fea2646970667358221220b3d6c8014a4cdc8ceb6a757e5979c770c3a6e1235ac5115447919fa9f15a00ef64736f6c634300081e0033",
}

// PostsABI is the input ABI used to generate the binding from.
// Deprecated: Use PostsMetaData.ABI instead.
var PostsABI = PostsMetaData.ABI

// PostsBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use PostsMetaData.Bin instead.
var PostsBin = PostsMetaData.Bin

// DeployPosts deploys a new Ethereum contract, binding an instance of Posts to it.
func DeployPosts(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Posts, error) {
	parsed, err := PostsMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(PostsBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Posts{PostsCaller: PostsCaller{contract: contract}, PostsTransactor: PostsTransactor{contract: contract}, PostsFilterer: PostsFilterer{contract: contract}}, nil
}

// Posts is an auto generated Go binding around an Ethereum contract.
type Posts struct {
	PostsCaller     // Read-only binding to the contract
	PostsTransactor // Write-only binding to the contract
	PostsFilterer   // Log filterer for contract events
}

// PostsCaller is an auto generated read-only Go binding around an Ethereum contract.
type PostsCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PostsTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PostsTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PostsFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PostsFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PostsSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PostsSession struct {
	Contract     *Posts            // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PostsCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PostsCallerSession struct {
	Contract *PostsCaller  // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// PostsTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PostsTransactorSession struct {
	Contract     *PostsTransactor  // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PostsRaw is an auto generated low-level Go binding around an Ethereum contract.
type PostsRaw struct {
	Contract *Posts // Generic contract binding to access the raw methods on
}

// PostsCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PostsCallerRaw struct {
	Contract *PostsCaller // Generic read-only contract binding to access the raw methods on
}

// PostsTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PostsTransactorRaw struct {
	Contract *PostsTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPosts creates a new instance of Posts, bound to a specific deployed contract.
func NewPosts(address common.Address, backend bind.ContractBackend) (*Posts, error) {
	contract, err := bindPosts(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Posts{PostsCaller: PostsCaller{contract: contract}, PostsTransactor: PostsTransactor{contract: contract}, PostsFilterer: PostsFilterer{contract: contract}}, nil
}

// NewPostsCaller creates a new read-only instance of Posts, bound to a specific deployed contract.
func NewPostsCaller(address common.Address, caller bind.ContractCaller) (*PostsCaller, error) {
	contract, err := bindPosts(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PostsCaller{contract: contract}, nil
}

// NewPostsTransactor creates a new write-only instance of Posts, bound to a specific deployed contract.
func NewPostsTransactor(address common.Address, transactor bind.ContractTransactor) (*PostsTransactor, error) {
	contract, err := bindPosts(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PostsTransactor{contract: contract}, nil
}

// NewPostsFilterer creates a new log filterer instance of Posts, bound to a specific deployed contract.
func NewPostsFilterer(address common.Address, filterer bind.ContractFilterer) (*PostsFilterer, error) {
	contract, err := bindPosts(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PostsFilterer{contract: contract}, nil
}

// bindPosts binds a generic wrapper to an already deployed contract.
func bindPosts(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PostsMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Posts *PostsRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Posts.Contract.PostsCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Posts *PostsRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Posts.Contract.PostsTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Posts *PostsRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Posts.Contract.PostsTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Posts *PostsCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Posts.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Posts *PostsTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Posts.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Posts *PostsTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Posts.Contract.contract.Transact(opts, method, params...)
}

// GetPosts is a free data retrieval call binding the contract method 0x9150bb55.
//
// Solidity: function getPosts(int64 _userID) view returns(bytes32[])
func (_Posts *PostsCaller) GetPosts(opts *bind.CallOpts, _userID int64) ([][32]byte, error) {
	var out []interface{}
	err := _Posts.contract.Call(opts, &out, "getPosts", _userID)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// GetPosts is a free data retrieval call binding the contract method 0x9150bb55.
//
// Solidity: function getPosts(int64 _userID) view returns(bytes32[])
func (_Posts *PostsSession) GetPosts(_userID int64) ([][32]byte, error) {
	return _Posts.Contract.GetPosts(&_Posts.CallOpts, _userID)
}

// GetPosts is a free data retrieval call binding the contract method 0x9150bb55.
//
// Solidity: function getPosts(int64 _userID) view returns(bytes32[])
func (_Posts *PostsCallerSession) GetPosts(_userID int64) ([][32]byte, error) {
	return _Posts.Contract.GetPosts(&_Posts.CallOpts, _userID)
}

// Posts is a free data retrieval call binding the contract method 0x5b4421da.
//
// Solidity: function posts(int64 , uint256 ) view returns(bytes32)
func (_Posts *PostsCaller) Posts(opts *bind.CallOpts, arg0 int64, arg1 *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _Posts.contract.Call(opts, &out, "posts", arg0, arg1)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Posts is a free data retrieval call binding the contract method 0x5b4421da.
//
// Solidity: function posts(int64 , uint256 ) view returns(bytes32)
func (_Posts *PostsSession) Posts(arg0 int64, arg1 *big.Int) ([32]byte, error) {
	return _Posts.Contract.Posts(&_Posts.CallOpts, arg0, arg1)
}

// Posts is a free data retrieval call binding the contract method 0x5b4421da.
//
// Solidity: function posts(int64 , uint256 ) view returns(bytes32)
func (_Posts *PostsCallerSession) Posts(arg0 int64, arg1 *big.Int) ([32]byte, error) {
	return _Posts.Contract.Posts(&_Posts.CallOpts, arg0, arg1)
}

// CreatePost is a paid mutator transaction binding the contract method 0x8f4fea57.
//
// Solidity: function createPost(int64 _userID, bytes32 _postHash) returns()
func (_Posts *PostsTransactor) CreatePost(opts *bind.TransactOpts, _userID int64, _postHash [32]byte) (*types.Transaction, error) {
	return _Posts.contract.Transact(opts, "createPost", _userID, _postHash)
}

// CreatePost is a paid mutator transaction binding the contract method 0x8f4fea57.
//
// Solidity: function createPost(int64 _userID, bytes32 _postHash) returns()
func (_Posts *PostsSession) CreatePost(_userID int64, _postHash [32]byte) (*types.Transaction, error) {
	return _Posts.Contract.CreatePost(&_Posts.TransactOpts, _userID, _postHash)
}

// CreatePost is a paid mutator transaction binding the contract method 0x8f4fea57.
//
// Solidity: function createPost(int64 _userID, bytes32 _postHash) returns()
func (_Posts *PostsTransactorSession) CreatePost(_userID int64, _postHash [32]byte) (*types.Transaction, error) {
	return _Posts.Contract.CreatePost(&_Posts.TransactOpts, _userID, _postHash)
}
